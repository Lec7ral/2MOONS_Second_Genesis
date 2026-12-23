package game

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GiveawayHandler reparte recursos a jugadores o a una alianza (ShowGiveawayPage).
func GiveawayHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var req struct {
			UserIDs     []int64 `json:"user_ids"`
			AllianceID  int64   `json:"alliance_id"`
			Metal       float64 `json:"metal"`
			Crystal     float64 `json:"crystal"`
			Deuterium   float64 `json:"deuterium"`
			DarkMatter  float64 `json:"darkmatter"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.Metal < 0 || req.Crystal < 0 || req.Deuterium < 0 || req.DarkMatter < 0 ||
			(req.Metal+req.Crystal+req.Deuterium+req.DarkMatter <= 0) {
			http.Error(w, "Cantidades inválidas", http.StatusBadRequest)
			return
		}
		if len(req.UserIDs) == 0 && req.AllianceID <= 0 {
			http.Error(w, "Indica usuarios o una alianza", http.StatusBadRequest)
			return
		}
		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		targets := append([]int64{}, req.UserIDs...)
		if req.AllianceID > 0 {
			var ids []int64
			rows, err := tx.Query(ctx, `SELECT id FROM users WHERE alliance_id = $1`, req.AllianceID)
			if err != nil {
				http.Error(w, "Error al consultar alianza", http.StatusInternalServerError)
				return
			}
			for rows.Next() {
				var id int64
				if err := rows.Scan(&id); err == nil {
					ids = append(ids, id)
				}
			}
			rows.Close()
			targets = append(targets, ids...)
		}
		seen := map[int64]bool{}
		count := 0
		for _, uid := range targets {
			if uid <= 0 || seen[uid] {
				continue
			}
			seen[uid] = true
			if req.DarkMatter > 0 {
				if _, err := tx.Exec(ctx, `UPDATE users SET darkmatter = darkmatter + $1 WHERE id = $2`,
					req.DarkMatter, uid); err != nil {
					http.Error(w, "Error al entregar materia oscura", http.StatusInternalServerError)
					return
				}
			}
			if req.Metal+req.Crystal+req.Deuterium > 0 {
				if _, err := tx.Exec(ctx, `UPDATE planets SET metal = metal + $1, crystal = crystal + $2,
					deuterium = deuterium + $3 WHERE user_id = $4 AND is_moon = FALSE`,
					req.Metal, req.Crystal, req.Deuterium, uid); err != nil {
					http.Error(w, "Error al entregar recursos", http.StatusInternalServerError)
					return
				}
			}
			count++
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"delivered_to": count})
	}
}

// MassMessageHandler envía un mensaje a todos los comandantes (ShowSendMessagesPage).
func MassMessageHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		actorID, _ := auth.GetUserIDFromContext(ctx)
		var req struct {
			Subject string `json:"subject"`
			Body    string `json:"body"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			strings.TrimSpace(req.Subject) == "" || strings.TrimSpace(req.Body) == "" {
			http.Error(w, "Asunto y mensaje obligatorios", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
			SELECT id, $1, $2, $3 FROM users WHERE username <> 'Renegados' AND banned = FALSE`,
			actorID, req.Subject, req.Body)
		if err != nil {
			http.Error(w, "Error al enviar mensaje masivo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"sent": tag.RowsAffected()})
	}
}

// AdminFleetsHandler lista flotas activas y permite cancelar una por DELETE.
func AdminFleetsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if r.Method == http.MethodDelete {
			id, err := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/admin/fleets/"), 10, 64)
			if err != nil {
				http.Error(w, "ID inválido", http.StatusBadRequest)
				return
			}
			tx, err := dbpool.Begin(ctx)
			if err != nil {
				http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
				return
			}
			defer tx.Rollback(ctx)
			if _, err := tx.Exec(ctx, `DELETE FROM events WHERE type = 'fleet_arrive'
				AND payload->>'fleet_id' = $1`, strconv.FormatInt(id, 10)); err != nil {
				http.Error(w, "Error al borrar evento", http.StatusInternalServerError)
				return
			}
			tag, err := tx.Exec(ctx, `DELETE FROM fleets WHERE id = $1 AND status = 'outbound'`, id)
			if err != nil {
				http.Error(w, "Error al cancelar flota", http.StatusInternalServerError)
				return
			}
			if tag.RowsAffected() == 0 {
				http.Error(w, "Flota no encontrada", http.StatusNotFound)
				return
			}
			if err := tx.Commit(ctx); err != nil {
				http.Error(w, "Error al confirmar", http.StatusInternalServerError)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"cancelled": id})
			return
		}
		rows, err := dbpool.Query(ctx, `SELECT f.id, f.user_id, u.username, f.mission,
			f.target_galaxy, f.target_system, f.target_position, f.arrival_at, f.status
			FROM fleets f JOIN users u ON u.id = f.user_id
			WHERE f.status = 'outbound' ORDER BY f.arrival_at LIMIT 100`)
		if err != nil {
			http.Error(w, "Error al consultar flotas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, uid int64
			var owner, status string
			var mission, g, s, p int
			var arrival string
			if err := rows.Scan(&id, &uid, &owner, &mission, &g, &s, &p, &arrival, &status); err != nil {
				http.Error(w, "Error al leer flotas", http.StatusInternalServerError)
				return
			}
			list = append(list, map[string]any{
				"id": id, "user_id": uid, "username": owner, "mission": mission,
				"galaxy": g, "system": s, "position": p, "arrival_at": arrival, "status": status,
			})
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// AdminLogsHandler muestra los últimos eventos (ShowLogPage / ShowFlyingFleetPage).
func AdminLogsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT id, user_id, type, payload, due_at, processed_at, attempts
			FROM events ORDER BY id DESC LIMIT 100`)
		if err != nil {
			http.Error(w, "Error al consultar eventos", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		list := []map[string]any{}
		for rows.Next() {
			var id, uid int64
			var typ string
			var payload []byte
			var due time.Time
			var processed *time.Time
			var attempts int
			if err := rows.Scan(&id, &uid, &typ, &payload, &due, &processed, &attempts); err != nil {
				http.Error(w, "Error al leer eventos", http.StatusInternalServerError)
				return
			}
			list = append(list, map[string]any{
				"id": id, "user_id": uid, "type": typ, "payload": string(payload),
				"due_at": due, "processed_at": processed, "attempts": attempts,
			})
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// AdminCronHandler ejecuta manualmente el cron diario o el limpiador.
func AdminCronHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		switch req.Name {
		case "daily":
			if err := RunDailyCron(r.Context(), dbpool); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
		case "clean":
			clean(r.Context(), dbpool)
		default:
			http.Error(w, "Cron desconocido (daily|clean)", http.StatusBadRequest)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"executed": req.Name})
	}
}
