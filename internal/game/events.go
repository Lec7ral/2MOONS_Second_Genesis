package game

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StartEventWorker procesa las tareas programadas (colas de construcción,
// investigaciones, flotas...) cuando vencen. Usa la tabla events como cola.
func StartEventWorker(ctx context.Context, dbpool *pgxpool.Pool, hub *ws.Hub) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for i := 0; i < 50; i++ {
				processed, err := processNextEvent(ctx, dbpool, hub)
				if err != nil {
					log.Printf("EventWorker: %v", err)
					break
				}
				if !processed {
					break
				}
			}
		}
	}
}

// maxEventAttempts es el número de reintentos antes de dar un evento por fallado.
// Evita que un evento poison pill bloquee toda la cola.
const maxEventAttempts = 3

type gameEvent struct {
	ID       int64
	UserID   int64
	PlanetID int64
	Type     string
	Payload  []byte
	Attempts int16
}

// processNextEvent procesa un evento vencido en su propia transacción.
func processNextEvent(ctx context.Context, dbpool *pgxpool.Pool, hub *ws.Hub) (bool, error) {
	tx, err := dbpool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var ev gameEvent
	err = tx.QueryRow(ctx, `SELECT id, user_id, planet_id, type, payload, attempts FROM events
		WHERE processed_at IS NULL AND due_at <= NOW()
		ORDER BY due_at LIMIT 1 FOR UPDATE SKIP LOCKED`).
		Scan(&ev.ID, &ev.UserID, &ev.PlanetID, &ev.Type, &ev.Payload, &ev.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	message, handleErr := handleEvent(ctx, tx, &ev)
	if handleErr != nil {
		// Confirmar el reintento o el dead-letter: un rollback dejaría el evento
		// con la misma due_at y bloquearía el resto de la cola indefinidamente.
		if ev.Attempts+1 >= maxEventAttempts {
			_, err = tx.Exec(ctx, `UPDATE events SET attempts = attempts + 1,
				last_error = $2, processed_at = NOW() WHERE id = $1`, ev.ID, handleErr.Error())
			log.Printf("EventWorker: evento %d (%s) descartado tras %d intentos: %v",
				ev.ID, ev.Type, maxEventAttempts, handleErr)
		} else {
			_, err = tx.Exec(ctx, `UPDATE events SET attempts = attempts + 1,
				last_error = $2, due_at = NOW() + INTERVAL '10 seconds' WHERE id = $1`,
				ev.ID, handleErr.Error())
			log.Printf("EventWorker: evento %d (%s) reintentado: %v", ev.ID, ev.Type, handleErr)
		}
		if err != nil {
			return false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return true, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE events SET processed_at = NOW() WHERE id = $1`, ev.ID); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	if message != nil {
		broadcast(hub, ev.UserID, *message)
	}
	return true, nil
}

// handleEvent despacha un evento y devuelve el mensaje a notificar, si lo hay.
func handleEvent(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	switch ev.Type {
	case "building":
		return completeBuilding(ctx, tx, ev)
	case "research":
		return completeResearch(ctx, tx, ev)
	case "fleet_arrive":
		return completeFleetArrival(ctx, tx, ev)
	case "fleet_return":
		return completeFleetReturn(ctx, tx, ev)
	case "shipyard":
		return completeShipyard(ctx, tx, ev)
	case "pve_respawn":
		return completePveRespawn(ctx, tx, ev)
	default:
		log.Printf("EventWorker: tipo de evento desconocido %q", ev.Type)
		return nil, nil
	}
}

// completeBuilding aplica el nivel construido, avanza la cola y programa el
// siguiente elemento si lo hay.
func completeBuilding(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		ElementID int `json:"element_id"`
		Level     int `json:"level"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, ev.PlanetID)
	if err != nil {
		return nil, err
	}
	planet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
	if err != nil {
		return nil, err
	}

	setBuildingLevel(&planet, payload.ElementID, payload.Level)

	var officersRaw string
	if err := tx.QueryRow(ctx, `SELECT officers FROM users WHERE id = $1`, ev.UserID).Scan(&officersRaw); err != nil {
		return nil, err
	}
	owner := &models.User{Officers: officersRaw}

	queue, err := ParseQueue(planet.BuildingQueue)
	if err != nil {
		return nil, err
	}
	if len(queue) > 0 {
		queue = queue[1:]
	}

	if len(queue) > 0 {
		next := queue[0]
		if element, ok := construction.Get(next.ElementID); ok {
			price := construction.Price(element, next.Level-1)
			next.DueAt = time.Now().Add(construction.BuildTime(element, price, buildTimeOptions(&planet, owner)))
			queue[0] = next
			_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'building', jsonb_build_object('element_id', $3::int, 'level', $4::int), $5)`,
				ev.UserID, planet.ID, next.ElementID, next.Level, next.DueAt)
			if err != nil {
				return nil, err
			}
		}
	}

	encoded, err := encodeQueue(queue)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, planetBuildingsUpdate, planetBuildingsArgs(&planet, encoded)...); err != nil {
		return nil, err
	}
	if err := upsertRecord(ctx, tx, ev.UserID, payload.ElementID, int64(payload.Level)); err != nil {
		return nil, err
	}

	return &WebSocketMessage{
		Type: "building_complete",
		Payload: map[string]interface{}{
			"planet_id":  planet.ID,
			"element_id": payload.ElementID,
			"level":      payload.Level,
			"queue":      queue,
		},
	}, nil
}

// completeResearch aplica la tecnología investigada y actualiza la cola.
func completeResearch(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		ElementID int `json:"element_id"`
		Level     int `json:"level"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return nil, err
	}

	rows, err := tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1 FOR UPDATE`, ev.UserID)
	if err != nil {
		return nil, err
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return nil, err
	}

	setResearchLevel(&user, payload.ElementID, payload.Level)

	queue, err := ParseQueue(user.ResearchQueue)
	if err != nil {
		return nil, err
	}
	if len(queue) > 0 {
		queue = queue[1:]
	}
	// Hoy la cola de investigación es de 1 elemento, así que no hay nada que
	// encadenar. Si se amplía, aquí se programaría el siguiente evento.
	if len(queue) > 0 {
		log.Printf("EventWorker: investigación con cola pendiente sin soporte de encadenado")
	}

	encoded, err := encodeQueue(queue)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, userTechsUpdate, userTechsArgs(&user, encoded)...); err != nil {
		return nil, err
	}
	if err := upsertRecord(ctx, tx, ev.UserID, payload.ElementID, int64(payload.Level)); err != nil {
		return nil, err
	}

	return &WebSocketMessage{
		Type: "research_complete",
		Payload: map[string]interface{}{
			"element_id": payload.ElementID,
			"level":      payload.Level,
			"queue":      queue,
		},
	}, nil
}

// broadcast envía un mensaje a todas las conexiones de un usuario.
func broadcast(hub *ws.Hub, userID int64, message WebSocketMessage) {
	if hub == nil {
		return
	}
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("broadcast: error al serializar mensaje: %v", err)
		return
	}
	for _, client := range hub.Snapshot() {
		if client.UserID != userID {
			continue
		}
		if err := client.Send(data); err != nil {
			log.Printf("broadcast: error al enviar a usuario %d: %v", userID, err)
		}
	}
}
