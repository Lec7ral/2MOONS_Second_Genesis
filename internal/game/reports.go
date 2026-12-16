package game

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ReportsHandler lista los últimos informes (espionaje, batalla) del usuario.
func ReportsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		rows, err := dbpool.Query(r.Context(), `SELECT id, type, planet_id, payload, created_at
			FROM reports WHERE user_id = $1 ORDER BY id DESC LIMIT 50`, userID)
		if err != nil {
			http.Error(w, "Error al consultar los informes", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type reportView struct {
			ID        int64           `json:"id"`
			Type      string          `json:"type"`
			PlanetID  *int64          `json:"planet_id"`
			Payload   json.RawMessage `json:"payload"`
			CreatedAt time.Time       `json:"created_at"`
		}

		reports := make([]reportView, 0)
		for rows.Next() {
			var (
				view    reportView
				payload []byte
			)
			if err := rows.Scan(&view.ID, &view.Type, &view.PlanetID, &payload, &view.CreatedAt); err != nil {
				http.Error(w, "Error al leer los informes", http.StatusInternalServerError)
				return
			}
			view.Payload = json.RawMessage(payload)
			reports = append(reports, view)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer los informes", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(reports)
	}
}
