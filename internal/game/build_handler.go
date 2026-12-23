package game

import (
	"encoding/json"
	"log"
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

// maxPlanetFields replica CalculateMaxPlanetFields del original.
func maxPlanetFields(p *models.Planet) int {
	return p.FieldMax + p.Terraformer*5 + p.MoonBase*3
}

var fieldBuildings = []int{1, 2, 3, 4, 6, 12, 14, 15, 21, 22, 23, 24, 31, 33, 34, 41, 42, 43, 44}

func usedPlanetFields(p *models.Planet, queue []QueueItem) int {
	used := 0
	for _, id := range fieldBuildings {
		used += buildingLevel(p, id)
	}
	for range queue {
		used++
	}
	return used
}

func checkPlanetFields(w http.ResponseWriter, p *models.Planet, queue []QueueItem) bool {
	if usedPlanetFields(p, queue)+1 > maxPlanetFields(p) {
		http.Error(w, "Campos insuficientes en el planeta", http.StatusConflict)
		return false
	}
	return true
}

// maxBuildQueue movements live in maxBuildQueueFor (configurable desde admin).

type buildRequest struct {
	ElementID int `json:"element_id"`
}

// BuildHandler encola la construcción de un edificio en un planeta.
func BuildHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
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
		if !ok || element.Kind != construction.Building {
			http.Error(w, "Edificio inválido", http.StatusBadRequest)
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
			if err == pgx.ErrNoRows {
				http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			} else {
				http.Error(w, "Error al procesar los datos del planeta", http.StatusInternalServerError)
			}
			return
		}
		if planet.UserID != userID {
			http.Error(w, "No tienes permiso sobre este planeta", http.StatusForbidden)
			return
		}
		if !checkLocation(w, element.ID, planet.IsMoon) {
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
		// Ponemos los recursos al día antes de cobrar la construcción.
		UpdatePlanetResources(&planet, UserTechs(&user))

		queue, err := ParseQueue(planet.BuildingQueue)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(queue) >= maxBuildQueueFor(&user) {
			http.Error(w, "La cola de construcción está llena", http.StatusConflict)
			return
		}
		if !checkPlanetFields(w, &planet, queue) {
			return
		}

		currentLevel := buildingLevel(&planet, element.ID)
		if currentLevel < 0 {
			http.Error(w, "Este edificio no existe en este planeta", http.StatusBadRequest)
			return
		}
		if !checkRequirements(w, element.ID, &planet, &user) {
			return
		}

		// Nivel objetivo teniendo en cuenta lo que ya está en cola.
		pending := 0
		for _, item := range queue {
			if item.ElementID == element.ID {
				pending++
			}
		}
		targetLevel := currentLevel + pending + 1

		if s := config.SettingsSnapshot(); s.EraEnabled {
			era, _, _ := currentEra(ctx, dbpool)
			if allowed, reason := eraAllowsBuilding(era, element.ID, targetLevel, s.EraMineCap); !allowed {
				http.Error(w, "Bloqueado por la era actual: "+reason, http.StatusForbidden)
				return
			}
		}

		price := construction.Price(element, targetLevel-1)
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

		if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar los recursos", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, planetBuildingsUpdate, planetBuildingsArgs(&planet, encoded)...); err != nil {
			http.Error(w, "Error al guardar la cola de construcción", http.StatusInternalServerError)
			return
		}

		// Solo el primer elemento de la cola programa el evento; el worker
		// encadena el siguiente al completar cada uno.
		if len(queue) == 1 {
			_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
				VALUES ($1, $2, 'building', jsonb_build_object('element_id', $3::int, 'level', $4::int), $5)`,
				userID, planet.ID, element.ID, targetLevel, dueAt)
			if err != nil {
				log.Printf("BuildHandler: error al programar construcción para planeta %d: %v", planet.ID, err)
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
			"message": "Construcción encolada",
			"queue":   queue,
		})
	}
}
