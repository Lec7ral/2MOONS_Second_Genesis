package game

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/moon"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// JumpGateHandler mueve naves entre dos lunas propias con puerta de salto.
func JumpGateHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		originID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID de luna inválido", http.StatusBadRequest)
			return
		}

		var req struct {
			TargetPlanetID int64         `json:"target_planet_id"`
			Ships          map[int]int64 `json:"ships"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}
		if req.TargetPlanetID == 0 || req.TargetPlanetID == originID {
			http.Error(w, "Destino inválido", http.StatusBadRequest)
			return
		}
		if len(req.Ships) == 0 {
			http.Error(w, "No has seleccionado naves", http.StatusBadRequest)
			return
		}
		for shipID, count := range req.Ships {
			if _, ok := fleet.Ships[shipID]; !ok {
				http.Error(w, "Nave desconocida", http.StatusBadRequest)
				return
			}
			if shipID == 212 {
				http.Error(w, "Los satélites solares no pueden usar la puerta", http.StatusBadRequest)
				return
			}
			if count <= 0 {
				http.Error(w, "Cantidad de naves inválida", http.StatusBadRequest)
				return
			}
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets
			WHERE id = ANY($1) ORDER BY id FOR UPDATE`, []int64{originID, req.TargetPlanetID})
		if err != nil {
			http.Error(w, "Error al consultar las lunas", http.StatusInternalServerError)
			return
		}
		planets, err := pgx.CollectRows(rows, pgx.RowToStructByName[models.Planet])
		if err != nil {
			http.Error(w, "Error al leer las lunas", http.StatusInternalServerError)
			return
		}

		var origin, target *models.Planet
		for i := range planets {
			switch planets[i].ID {
			case originID:
				origin = &planets[i]
			case req.TargetPlanetID:
				target = &planets[i]
			}
		}
		if origin == nil || target == nil {
			http.Error(w, "Luna no encontrada", http.StatusNotFound)
			return
		}
		if origin.UserID != userID || target.UserID != userID {
			http.Error(w, "Solo puedes saltar entre tus propias lunas", http.StatusForbidden)
			return
		}
		if !origin.IsMoon || !target.IsMoon || origin.JumpGate == 0 || target.JumpGate == 0 {
			http.Error(w, "Ambas lunas necesitan puerta de salto", http.StatusBadRequest)
			return
		}

		gateWait := time.Duration(config.SettingsSnapshot().GateWaitTime) * time.Second
		now := time.Now()
		for _, p := range []*models.Planet{origin, target} {
			if p.LastJumpTime != nil && !moon.JumpReady(*p.LastJumpTime, now, gateWait) {
				next := p.LastJumpTime.Add(gateWait)
				http.Error(w, fmt.Sprintf("Puerta en recarga hasta %s", next.Format(time.RFC3339)), http.StatusConflict)
				return
			}
		}

		originShips, err := ParseCounts(origin.Ships)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := RemoveCounts(originShips, req.Ships); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		targetShips, err := ParseCounts(target.Ships)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		AddCounts(targetShips, req.Ships)

		originJSON, err := EncodeCounts(originShips)
		if err != nil {
			http.Error(w, "Error al serializar las naves", http.StatusInternalServerError)
			return
		}
		targetJSON, err := EncodeCounts(targetShips)
		if err != nil {
			http.Error(w, "Error al serializar las naves", http.StatusInternalServerError)
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, last_jump_time = $2 WHERE id = $3`,
			originJSON, now, origin.ID); err != nil {
			http.Error(w, "Error al actualizar la luna de origen", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, last_jump_time = $2 WHERE id = $3`,
			targetJSON, now, target.ID); err != nil {
			http.Error(w, "Error al actualizar la luna de destino", http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar el salto", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"origin_ships": originShips,
			"target_ships": targetShips,
			"next_jump_at": now.Add(gateWait),
		})
	}
}
