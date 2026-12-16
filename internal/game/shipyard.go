package game

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// HangarItem es una entrada de la cola del astillero.
type HangarItem struct {
	ElementID int       `json:"element_id"`
	Count     int64     `json:"count"`
	DueAt     time.Time `json:"due_at"`
}

// maxHangarQueue limita la cola del astillero.
const maxHangarQueue = 10

// ParseHangarQueue decodifica la cola del astillero almacenada en el planeta.
func ParseHangarQueue(raw *string) ([]HangarItem, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	var queue []HangarItem
	if err := json.Unmarshal([]byte(*raw), &queue); err != nil {
		return nil, fmt.Errorf("cola del astillero inválida: %w", err)
	}
	return queue, nil
}

// encodeHangarQueue serializa la cola del astillero.
func encodeHangarQueue(queue []HangarItem) (*string, error) {
	if len(queue) == 0 {
		return nil, nil
	}
	data, err := json.Marshal(queue)
	if err != nil {
		return nil, err
	}
	encoded := string(data)
	return &encoded, nil
}

// hangarTimeOptions toma los edificios del planeta que aceleran el astillero.
func hangarTimeOptions(p *models.Planet) construction.TimeOptions {
	opts := construction.DefaultTimeOptions()
	opts.Hangar = p.Hangar
	opts.NanoFactory = p.NanoFactory
	return opts
}

// totalPrice calcula el coste de `count` unidades de un elemento.
func totalPrice(element construction.Element, count int64) construction.Resources {
	unit := construction.Price(element, 0)
	return construction.Resources{
		Metal:     unit.Metal * float64(count),
		Crystal:   unit.Crystal * float64(count),
		Deuterium: unit.Deuterium * float64(count),
		Energy:    unit.Energy * float64(count),
	}
}

type shipyardRequest struct {
	ElementID int   `json:"element_id"`
	Count     int64 `json:"count"`
}

// ShipyardHandler encola la construcción de naves o defensas en un planeta.
func ShipyardHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		planetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID de planeta inválido", http.StatusBadRequest)
			return
		}

		var req shipyardRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}

		element, ok := construction.Get(req.ElementID)
		if !ok || (element.Kind != construction.Ship && element.Kind != construction.Defense) {
			http.Error(w, "Nave o defensa inválida", http.StatusBadRequest)
			return
		}
		if req.Count <= 0 || req.Count > 100000 {
			http.Error(w, "Cantidad inválida", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, planetID)
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}
		planet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		if err != nil {
			http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			return
		}
		if planet.UserID != userID {
			http.Error(w, "No tienes permiso sobre este planeta", http.StatusForbidden)
			return
		}
		if planet.Hangar < 1 {
			http.Error(w, "Necesitas un astillero (hangar) al menos de nivel 1", http.StatusBadRequest)
			return
		}

		rows, err = tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, userID)
		if err != nil {
			http.Error(w, "Error al consultar el usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if !checkRequirements(w, element.ID, &planet, &user) {
			return
		}
		UpdatePlanetResources(&planet, UserTechs(&user))

		queue, err := ParseHangarQueue(planet.HangarQueue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(queue) >= maxHangarQueue {
			http.Error(w, "La cola del astillero está llena", http.StatusConflict)
			return
		}

		price := totalPrice(element, req.Count)
		if planet.Metal < price.Metal || planet.Crystal < price.Crystal || planet.Deuterium < price.Deuterium {
			http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
			return
		}
		planet.Metal -= price.Metal
		planet.Crystal -= price.Crystal
		planet.Deuterium -= price.Deuterium

		duration := construction.BuildTime(element, price, hangarTimeOptions(&planet))

		dueAt := time.Now().Add(duration)
		if n := len(queue); n > 0 {
			dueAt = queue[n-1].DueAt.Add(duration)
		}
		queue = append(queue, HangarItem{ElementID: element.ID, Count: req.Count, DueAt: dueAt})

		encoded, err := encodeHangarQueue(queue)
		if err != nil {
			http.Error(w, "Error al guardar la cola", http.StatusInternalServerError)
			return
		}

		if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar los recursos", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE planets SET hangar_queue = $1 WHERE id = $2`, encoded, planet.ID); err != nil {
			http.Error(w, "Error al guardar la cola del astillero", http.StatusInternalServerError)
			return
		}

		if len(queue) == 1 {
			_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'shipyard', jsonb_build_object('element_id', $3, 'count', $4), $5)`,
				userID, planet.ID, element.ID, req.Count, dueAt)
			if err != nil {
				http.Error(w, "Error al programar la construcción", http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la construcción", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Unidades encoladas",
			"queue":   queue,
		})
	}
}

// completeShipyard añade las unidades construidas al planeta y encadena la cola.
func completeShipyard(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		ElementID int   `json:"element_id"`
		Count     int64 `json:"count"`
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

	element, ok := construction.Get(payload.ElementID)
	if !ok {
		return nil, fmt.Errorf("elemento %d desconocido", payload.ElementID)
	}

	ships, err := ParseCounts(planet.Ships)
	if err != nil {
		return nil, err
	}
	defenses, err := ParseCounts(planet.Defenses)
	if err != nil {
		return nil, err
	}
	if element.Kind == construction.Ship {
		ships[payload.ElementID] += payload.Count
	} else {
		defenses[payload.ElementID] += payload.Count
	}
	shipsJSON, err := EncodeCounts(ships)
	if err != nil {
		return nil, err
	}
	defensesJSON, err := EncodeCounts(defenses)
	if err != nil {
		return nil, err
	}

	queue, err := ParseHangarQueue(planet.HangarQueue)
	if err != nil {
		return nil, err
	}
	if len(queue) > 0 {
		queue = queue[1:]
	}
	if len(queue) > 0 {
		next := queue[0]
		if nextElement, ok := construction.Get(next.ElementID); ok {
			price := totalPrice(nextElement, next.Count)
			next.DueAt = time.Now().Add(construction.BuildTime(nextElement, price, hangarTimeOptions(&planet)))
			queue[0] = next
			if _, err := tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'shipyard', jsonb_build_object('element_id', $3, 'count', $4), $5)`,
				ev.UserID, planet.ID, next.ElementID, next.Count, next.DueAt); err != nil {
				return nil, err
			}
		}
	}

	encoded, err := encodeHangarQueue(queue)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, defenses = $2, hangar_queue = $3 WHERE id = $4`,
		shipsJSON, defensesJSON, encoded, planet.ID); err != nil {
		return nil, err
	}

	return &WebSocketMessage{
		Type: "shipyard_complete",
		Payload: map[string]interface{}{
			"planet_id":  planet.ID,
			"element_id": payload.ElementID,
			"count":      payload.Count,
			"queue":      queue,
		},
	}, nil
}
