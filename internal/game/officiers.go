package game

import (
	"encoding/json"
	"net/http"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
	"github.com/jackc/pgx/v5/pgxpool"
)

func officierLevel(u *models.User, id int) int {
	if u == nil || u.Officers == "" {
		return 0
	}
	return parseOfficers(u.Officers)[id]
}

// OfficiersHandler lista (GET) o contrata (POST) oficiales con materia oscura.
func OfficiersHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No autenticado", http.StatusUnauthorized)
			return
		}

		var officersRaw string
		var darkmatter float64
		err := dbpool.QueryRow(r.Context(), `SELECT officers, darkmatter FROM users WHERE id = $1`, userID).
			Scan(&officersRaw, &darkmatter)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		levels := parseOfficers(officersRaw)

		if r.Method == http.MethodPost {
			var req struct {
				ElementID int `json:"element_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			spec, ok := officier.Get(req.ElementID)
			if !ok {
				http.Error(w, "Oficial desconocido", http.StatusBadRequest)
				return
			}
			level := levels[spec.ID]
			if err := officier.ValidateLevel(spec, level+1); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			cost := float64(officier.Cost(spec, level))
			if darkmatter < cost {
				http.Error(w, "Materia oscura insuficiente", http.StatusBadRequest)
				return
			}
			levels[spec.ID] = level + 1
			encoded, err := json.Marshal(levels)
			if err != nil {
				http.Error(w, "Error al guardar", http.StatusInternalServerError)
				return
			}
			if _, err := dbpool.Exec(r.Context(), `UPDATE users SET officers = $1, darkmatter = darkmatter - $2 WHERE id = $3`,
				string(encoded), cost, userID); err != nil {
				http.Error(w, "Error al contratar oficial", http.StatusInternalServerError)
				return
			}
			darkmatter -= cost
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"element_id": spec.ID, "level": level + 1, "darkmatter": darkmatter,
			})
			return
		}

		type view struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`
			Level    int    `json:"level"`
			MaxLevel int    `json:"max_level"`
			CostDM   int    `json:"cost_dm"`
		}
		list := make([]view, 0, len(officier.Catalog))
		for _, spec := range officier.Catalog {
			level := levels[spec.ID]
			cost := 0
			if level < spec.MaxLevel {
				cost = officier.Cost(spec, level)
			}
			list = append(list, view{ID: spec.ID, Name: spec.Name, Level: level, MaxLevel: spec.MaxLevel, CostDM: cost})
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"darkmatter": darkmatter, "officiers": list})
	}
}
