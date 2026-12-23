package game

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// maxResearchQueue se toma de config.SettingsSnapshot().MaxElementsTech.

// ResearchHandler encola una investigación para el usuario en un planeta.
func ResearchHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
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

		var req buildRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}

		element, ok := construction.Get(req.ElementID)
		if !ok || element.Kind != construction.Research {
			http.Error(w, "Tecnología inválida", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		// Bloquear usuario y planeta para evitar carreras.
		rows, err := tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1 FOR UPDATE`, userID)
		if err != nil {
			http.Error(w, "Error al consultar el usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}

		rows, err = tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, planetID)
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

		UpdatePlanetResources(&planet, UserTechs(&user))

		queue, err := ParseQueue(user.ResearchQueue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(queue) >= config.SettingsSnapshot().MaxElementsTech {
			http.Error(w, "La cola de investigación está llena", http.StatusConflict)
			return
		}

		currentLevel := researchLevel(&user, element.ID)
		if currentLevel < 0 {
			http.Error(w, "Tecnología no soportada", http.StatusBadRequest)
			return
		}
		if !checkRequirements(w, element.ID, &planet, &user) {
			return
		}
		pending := 0
		for _, item := range queue {
			if item.ElementID == element.ID {
				pending++
			}
		}
		targetLevel := currentLevel + pending + 1

		price := construction.Price(element, targetLevel-1)
		if price.Energy > 0 && planet.Energy-planet.EnergyUsed < price.Energy {
			http.Error(w, "Energía insuficiente", http.StatusBadRequest)
			return
		}
		if planet.Metal < price.Metal || planet.Crystal < price.Crystal || planet.Deuterium < price.Deuterium {
			http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
			return
		}
		planet.Metal -= price.Metal
		planet.Crystal -= price.Crystal
		planet.Deuterium -= price.Deuterium

		duration := construction.BuildTime(element, price, buildTimeOptions(&planet, &user))

		dueAt := time.Now().Add(duration)
		if n := len(queue); n > 0 {
			dueAt = queue[n-1].DueAt.Add(duration)
		}
		queue = append(queue, QueueItem{ElementID: element.ID, Level: targetLevel, DueAt: dueAt})

		encoded, err := encodeQueue(queue)
		if err != nil {
			http.Error(w, "Error al guardar la cola", http.StatusInternalServerError)
			return
		}

		if _, err := tx.Exec(ctx, `UPDATE users SET research_queue = $1 WHERE id = $2`, encoded, userID); err != nil {
			http.Error(w, "Error al guardar la cola de investigación", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar los recursos", http.StatusInternalServerError)
			return
		}

		if len(queue) == 1 {
			_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'research', jsonb_build_object('element_id', $3::int, 'level', $4::int), $5)`,
				userID, planet.ID, element.ID, targetLevel, dueAt)
			if err != nil {
				http.Error(w, "Error al programar la investigación", http.StatusInternalServerError)
				return
			}
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la investigación", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "Investigación encolada",
			"queue":   queue,
		})
	}
}
