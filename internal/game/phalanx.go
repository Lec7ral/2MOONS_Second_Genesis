package game

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/moon"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// flyingFleet es una flota en vuelo visible en la falange.
type flyingFleet struct {
	ID             int64           `json:"id"`
	UserID         int64           `json:"user_id"`
	StartPlanetID  int64           `json:"start_planet_id"`
	TargetGalaxy   int             `json:"target_galaxy"`
	TargetSystem   int             `json:"target_system"`
	TargetPosition int             `json:"target_position"`
	Mission        int             `json:"mission"`
	Ships          json.RawMessage `json:"ships"`
	DepartureAt    time.Time       `json:"departure_at"`
	ArrivalAt      time.Time       `json:"arrival_at"`
	ReturnAt       *time.Time      `json:"return_at"`
	Status         string          `json:"status"`
}

// PhalanxHandler escanea un sistema solar desde una luna con falange.
func PhalanxHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}
		moonID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID de luna inválido", http.StatusBadRequest)
			return
		}

		var req struct {
			TargetGalaxy   int `json:"target_galaxy"`
			TargetSystem   int `json:"target_system"`
			TargetPosition int `json:"target_position"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}
		if req.TargetGalaxy < 1 || req.TargetGalaxy > 9 || req.TargetSystem < 1 || req.TargetSystem > 400 {
			http.Error(w, "Coordenadas inválidas", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, moonID)
		if err != nil {
			http.Error(w, "Error al consultar la luna", http.StatusInternalServerError)
			return
		}
		phalanxMoon, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		if err != nil {
			http.Error(w, "Luna no encontrada", http.StatusNotFound)
			return
		}
		if phalanxMoon.UserID != userID {
			http.Error(w, "No tienes permiso sobre esta luna", http.StatusForbidden)
			return
		}
		if !phalanxMoon.IsMoon {
			http.Error(w, "La falange solo funciona desde una luna", http.StatusBadRequest)
			return
		}
		if !moon.PhalanxAllowed(phalanxMoon.Phalanx, phalanxMoon.Galaxy, phalanxMoon.System,
			req.TargetGalaxy, req.TargetSystem, phalanxMoon.Deuterium) {
			http.Error(w, "Fuera de rango de la falange o sin deuterio suficiente (5000)", http.StatusBadRequest)
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE planets SET deuterium = deuterium - $1 WHERE id = $2`,
			moon.PhalanxDeuterium, moonID); err != nil {
			http.Error(w, "Error al cobrar el escaneo", http.StatusInternalServerError)
			return
		}

		rows, err = tx.Query(ctx, `SELECT id, user_id, start_planet_id, target_galaxy,
			target_system, target_position, mission, ships, departure_at, arrival_at,
			return_at, status
			FROM fleets WHERE target_galaxy = $1 AND target_system = $2
			AND status = 'outbound' AND arrival_at > NOW()
			AND NOT EXISTS (SELECT 1 FROM users u WHERE u.id = fleets.user_id
				AND u.talent_faction = 'mando' AND u.talent_active_until > NOW())
			ORDER BY arrival_at LIMIT 200`, req.TargetGalaxy, req.TargetSystem)
		if err != nil {
			http.Error(w, "Error al consultar las flotas", http.StatusInternalServerError)
			return
		}

		fleets := make([]flyingFleet, 0)
		for rows.Next() {
			var (
				f     flyingFleet
				ships string
			)
			if err := rows.Scan(&f.ID, &f.UserID, &f.StartPlanetID, &f.TargetGalaxy,
				&f.TargetSystem, &f.TargetPosition, &f.Mission, &ships, &f.DepartureAt,
				&f.ArrivalAt, &f.ReturnAt, &f.Status); err != nil {
				rows.Close()
				http.Error(w, "Error al leer las flotas", http.StatusInternalServerError)
				return
			}
			f.Ships = json.RawMessage(ships)
			fleets = append(fleets, f)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer las flotas", http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar el escaneo", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"galaxy":         req.TargetGalaxy,
			"system":         req.TargetSystem,
			"position":       req.TargetPosition,
			"deuterium_left": phalanxMoon.Deuterium - moon.PhalanxDeuterium,
			"fleets":         fleets,
		})
	}
}
