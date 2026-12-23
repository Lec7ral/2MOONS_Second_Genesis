package game

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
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

// maxHangarQueue se toma de config.SettingsSnapshot().MaxElementsShips.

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
func hangarTimeOptions(p *models.Planet, u *models.User) construction.TimeOptions {
	s := config.SettingsSnapshot()
	opts := construction.TimeOptions{
		GameSpeed:       s.GameSpeed,
		MinBuildTime:    time.Duration(s.MinBuildTime) * time.Second,
		BuildTimeFactor: 1,
	}
	opts.Hangar = p.Hangar
	opts.NanoFactory = p.NanoFactory
	if u != nil {
		b := officier.Compute(parseOfficers(u.Officers))
		factor := math.Max(0.1, 1-b.BuildTimeBonus-b.DefenseTimeBonus)
		if u.TalentFaction != nil && *u.TalentFaction == "mando" {
			factor = math.Max(0.1, factor*0.85)
		}
		opts.BuildTimeFactor = factor
	}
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
		s := config.SettingsSnapshot()
		if req.Count <= 0 || req.Count > s.MaxFleetPerBuild {
			http.Error(w, "Cantidad inválida", http.StatusBadRequest)
			return
		}

		if s := config.SettingsSnapshot(); s.EraEnabled {
			era, _, _ := currentEra(ctx, dbpool)
			if allowed, reason := eraAllowsElement(era, element.ID); !allowed {
				http.Error(w, "Bloqueado por la era actual: "+reason, http.StatusForbidden)
				return
			}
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
		if len(queue) >= config.SettingsSnapshot().MaxElementsShips {
			http.Error(w, "La cola del astillero está llena", http.StatusConflict)
			return
		}

		if element.ID == 502 || element.ID == 503 {
			// getMaxConstructibleRockets del original: 502 ocupa 1 hueco, 503 ocupa 2.
			s := config.SettingsSnapshot()
			max := int64(planet.MissileSilo) * 10 * int64(math.Max(1, math.Floor(s.SiloFactor)))
			counts, _ := ParseCounts(planet.Ships)
			used := counts[502] + 2*counts[503]
			for _, q := range queue {
				if q.ElementID == 502 {
					used += q.Count
				} else if q.ElementID == 503 {
					used += 2 * q.Count
				}
			}
			need := req.Count
			if element.ID == 503 {
				need *= 2
			}
			if used+need > max {
				http.Error(w, "Límite de misiles del silo alcanzado", http.StatusConflict)
				return
			}
		}

		price := totalPrice(element, req.Count)
		if planet.Metal < price.Metal || planet.Crystal < price.Crystal || planet.Deuterium < price.Deuterium {
			http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
			return
		}
		planet.Metal -= price.Metal
		planet.Crystal -= price.Crystal
		planet.Deuterium -= price.Deuterium

		duration := construction.BuildTime(element, price, hangarTimeOptions(&planet, &user))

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
				VALUES ($1, $2, 'shipyard', jsonb_build_object('element_id', $3::int, 'count', $4::bigint), $5)`,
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
		if err := upsertRecord(ctx, tx, ev.UserID, payload.ElementID, ships[payload.ElementID]); err != nil {
			return nil, err
		}
	} else {
		defenses[payload.ElementID] += payload.Count
		if err := upsertRecord(ctx, tx, ev.UserID, payload.ElementID, defenses[payload.ElementID]); err != nil {
			return nil, err
		}
	}
	shipsJSON, err := EncodeCounts(ships)
	if err != nil {
		return nil, err
	}
	defensesJSON, err := EncodeCounts(defenses)
	if err != nil {
		return nil, err
	}

	var officersRaw string
	if err := tx.QueryRow(ctx, `SELECT officers FROM users WHERE id = $1`, ev.UserID).Scan(&officersRaw); err != nil {
		return nil, err
	}
	owner := &models.User{Officers: officersRaw}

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
			next.DueAt = time.Now().Add(construction.BuildTime(nextElement, price, hangarTimeOptions(&planet, owner)))
			queue[0] = next
			if _, err := tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'shipyard', jsonb_build_object('element_id', $3::int, 'count', $4::bigint), $5)`,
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
