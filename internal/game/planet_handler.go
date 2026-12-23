package game

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MeHandler devuelve los datos básicos del usuario autenticado.
func MeHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		var id int64
		var username string
		var mainPlanetID *int64
		var allianceID *int64
		var allianceRankID int
		var alloys float64
		var authLevel int
		var banned bool
		var commandPoints float64
		var commanderUntil *time.Time
		var cosmeticSkin string
		var talentFaction *string
		var medalsRaw string
		err := dbpool.QueryRow(r.Context(),
			`SELECT id, username, main_planet_id, alliance_id, alliance_rank_id, alloys, auth_level, banned,
				command_points, commander_until, cosmetic_skin, talent_faction, medals FROM users WHERE id = $1`, userID).
			Scan(&id, &username, &mainPlanetID, &allianceID, &allianceRankID, &alloys, &authLevel, &banned,
				&commandPoints, &commanderUntil, &cosmeticSkin, &talentFaction, &medalsRaw)
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		commanderActive := commanderUntil != nil && commanderUntil.After(time.Now())
		var medals []string
		_ = json.Unmarshal([]byte(medalsRaw), &medals)
		if medals == nil {
			medals = []string{}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":               id,
			"username":         username,
			"main_planet_id":   mainPlanetID,
			"alliance_id":      allianceID,
			"alliance_rank_id": allianceRankID,
			"alloys":           alloys,
			"auth_level":       authLevel,
			"banned":           banned,
			"command_points":   commandPoints,
			"commander_active": commanderActive,
			"commander_until":  commanderUntil,
			"cosmetic_skin":    cosmeticSkin,
			"talent_faction":   talentFaction,
			"medals":           medals,
		})
	}
}

// PlanetsHandler lista los planetas y lunas del usuario autenticado.
func PlanetsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		rows, err := dbpool.Query(r.Context(), `SELECT id, name, is_moon, galaxy, system, position, planet_type
			FROM planets WHERE user_id = $1 ORDER BY planet_type, id`, userID)
		if err != nil {
			http.Error(w, "Error al consultar los planetas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type planetSummary struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			IsMoon     bool   `json:"is_moon"`
			Galaxy     int    `json:"galaxy"`
			System     int    `json:"system"`
			Position   int    `json:"position"`
			PlanetType int    `json:"planet_type"`
		}

		planets := make([]planetSummary, 0)
		for rows.Next() {
			var p planetSummary
			if err := rows.Scan(&p.ID, &p.Name, &p.IsMoon, &p.Galaxy, &p.System, &p.Position, &p.PlanetType); err != nil {
				http.Error(w, "Error al leer los planetas", http.StatusInternalServerError)
				return
			}
			planets = append(planets, p)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer los planetas", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(planets)
	}
}

func GetPlanetHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		userID, ok := auth.GetUserIDFromContext(ctx)
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		vars := mux.Vars(r)
		planetID, err := strconv.ParseInt(vars["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID de planeta inválido", http.StatusBadRequest)
			return
		}

		rows, err := dbpool.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1`, planetID)
		if err != nil {
			http.Error(w, "Error al consultar el planeta", http.StatusInternalServerError)
			return
		}

		planet, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			} else {
				http.Error(w, "Error al procesar los datos del planeta", http.StatusInternalServerError)
			}
			return
		}

		if planet.UserID != userID {
			http.Error(w, "No tienes permiso para ver este planeta", http.StatusForbidden)
			return
		}

		var user models.User
		err = dbpool.QueryRow(ctx, `SELECT energy_tech, metal_proc_tech, crystal_proc_tech,
			deuterium_proc_tech, officers, talent_faction, talent_active_until FROM users WHERE id = $1`, userID).
			Scan(&user.EnergyTech, &user.MetalProcTech, &user.CrystalProcTech, &user.DeuteriumProcTech, &user.Officers,
				&user.TalentFaction, &user.TalentActiveUntil)
		if err != nil {
			http.Error(w, "Error al consultar las tecnologías del usuario", http.StatusInternalServerError)
			return
		}

		UpdatePlanetResources(&planet, UserTechs(&user))

		if _, err := dbpool.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar los recursos actualizados", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(planet)
	}
}
