package game

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StatusHandler devuelve estadísticas públicas del servidor para la portada.
func StatusHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var players, planets, alliances int
		if err := dbpool.QueryRow(r.Context(), `SELECT
			(SELECT COUNT(*) FROM users WHERE username <> 'Renegados'),
			(SELECT COUNT(*) FROM planets WHERE is_moon = FALSE),
			(SELECT COUNT(*) FROM alliances)`).Scan(&players, &planets, &alliances); err != nil {
			http.Error(w, "Error al consultar el estado", http.StatusInternalServerError)
			return
		}
		s := config.SettingsSnapshot()
		era, _, _ := currentEra(r.Context(), dbpool)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"online":                 true,
			"server_name":            s.ServerName,
			"news_text":              s.NewsText,
			"players":                players,
			"planets":                planets,
			"alliances":              alliances,
			"forum_url":              s.ForumURL,
			"darkmatter_cost_trader": s.DarkmatterCostTrader,
			"trade_allowed_ships":    s.TradeAllowedShips,
			"trade_charge":           s.TradeCharge,
			"era":                    "Era " + strconv.Itoa(era) + " · " + eraNames[era],
			"game_disable":           s.GameDisable,
			"close_reason":           s.CloseReason,
			"uni_name":               s.UniName,
			"game_name":              s.GameName,
			"chat_botname":           s.ChatBotName,
			"overview_newsframe":     s.OverviewNewsFrame,
			"max_elements_build":     s.MaxElementsBuild,
			"max_elements_tech":      s.MaxElementsTech,
			"max_elements_ships":     s.MaxElementsShips,
			"max_fleet_per_build":    s.MaxFleetPerBuild,
			"max_galaxy":             s.MaxGalaxy,
			"max_system":             s.MaxSystem,
			"max_planets":            s.MaxPlanets,
			"lang":                   s.Lang,
			"noobprotection":         s.NoobProtection,
			"moduls":                 s.Moduls,
		})
	}
}

// AdminConfigHandler lee (GET) o actualiza (PUT) la configuración del servidor.
func AdminConfigHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(config.SettingsSnapshot())
			return
		}

		var patch map[string]json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		updated, err := config.UpdateSettings(r.Context(), dbpool, patch)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updated)
	}
}

// AdminUsersHandler lista usuarios con su rango y estado.
func AdminUsersHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT u.id, u.username, u.email, u.auth_level, u.banned,
			u.created_at, u.last_login, u.alliance_id, COUNT(p.id)
			FROM users u LEFT JOIN planets p ON p.user_id = u.id AND p.planet_type = 1
			GROUP BY u.id ORDER BY u.id LIMIT 200`)
		if err != nil {
			http.Error(w, "Error al consultar usuarios", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type adminUser struct {
			ID          int64  `json:"id"`
			Username    string `json:"username"`
			Email       string `json:"email"`
			AuthLevel   int    `json:"auth_level"`
			Banned      bool   `json:"banned"`
			CreatedAt   string `json:"created_at"`
			LastLogin   string `json:"last_login"`
			AllianceID  *int64 `json:"alliance_id"`
			PlanetCount int64  `json:"planet_count"`
		}

		users := make([]adminUser, 0)
		for rows.Next() {
			var u adminUser
			var created, login interface{}
			if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.AuthLevel, &u.Banned,
				&created, &login, &u.AllianceID, &u.PlanetCount); err != nil {
				http.Error(w, "Error al leer usuarios", http.StatusInternalServerError)
				return
			}
			u.CreatedAt = created.(interface{ String() string }).String()
			u.LastLogin = login.(interface{ String() string }).String()
			users = append(users, u)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer usuarios", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	}
}

// AdminBanHandler suspende o reactiva una cuenta (nunca al propio admin).
func AdminBanHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		targetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			Banned bool `json:"banned"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(r.Context(), `UPDATE users SET banned = $1,
			banned_at = CASE WHEN $1 THEN NOW() ELSE NULL END
			WHERE id = $2 AND username <> 'admin'`, req.Banned, targetID)
		if err != nil {
			http.Error(w, "Error al actualizar la cuenta", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Usuario no encontrado o protegido", http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
