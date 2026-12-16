package game

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/colonize"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Misiones de flota soportadas.
const (
	MissionAttack     = 1
	MissionTransport  = 3
	MissionDeploy     = 4
	MissionSpy        = 6
	MissionColonize   = 7
	MissionRecycle    = 8
	MissionDestroy    = 9
	MissionExpedition = 15
)

type sendFleetRequest struct {
	TargetGalaxy   int           `json:"target_galaxy"`
	TargetSystem   int           `json:"target_system"`
	TargetPosition int           `json:"target_position"`
	Mission        int           `json:"mission"`
	Ships          map[int]int64 `json:"ships"`
	Metal          float64       `json:"metal"`
	Crystal        float64       `json:"crystal"`
	Deuterium      float64       `json:"deuterium"`
	Speed          int           `json:"speed"` // 1-10 (10 = 100%)
}

// GameSpeedFactor convierte fleet_speed en el factor del original (fleet_speed/2500).
func GameSpeedFactor(fleetSpeed float64) float64 {
	if fleetSpeed <= 0 {
		return 1
	}
	return fleetSpeed / 2500
}

// SendFleetHandler envía una flota desde un planeta hacia un destino.
func SendFleetHandler(dbpool *pgxpool.Pool, fleetSpeed float64) http.HandlerFunc {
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

		var req sendFleetRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}

		if req.Speed == 0 {
			req.Speed = 10
		}
		if req.Speed < 1 || req.Speed > 10 {
			http.Error(w, "Velocidad inválida (1-10)", http.StatusBadRequest)
			return
		}
		if req.Mission == 0 {
			req.Mission = MissionTransport
		}
		if req.Mission != MissionTransport && req.Mission != MissionAttack &&
			req.Mission != MissionSpy && req.Mission != MissionDestroy &&
			req.Mission != MissionColonize && req.Mission != MissionDeploy &&
			req.Mission != MissionRecycle && req.Mission != MissionExpedition {
			http.Error(w, "Misión no soportada todavía", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionSpy && req.Ships[210] == 0 {
			http.Error(w, "La misión de espionaje requiere al menos una sonda (210)", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionDestroy && req.Ships[214] == 0 {
			http.Error(w, "La destrucción de luna requiere al menos una estrella de la muerte (214)", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionColonize && req.Ships[208] == 0 {
			http.Error(w, "La colonización requiere al menos un colonizador (208)", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionRecycle && req.Ships[209] == 0 {
			http.Error(w, "El reciclaje requiere al menos un reciclador (209)", http.StatusBadRequest)
			return
		}
		if len(req.Ships) == 0 {
			http.Error(w, "Debes enviar al menos una nave", http.StatusBadRequest)
			return
		}
		if req.TargetGalaxy < 1 || req.TargetGalaxy > 9 ||
			req.TargetSystem < 1 || req.TargetSystem > 400 ||
			req.TargetPosition < 1 || req.TargetPosition > 15 {
			http.Error(w, "Coordenadas de destino inválidas", http.StatusBadRequest)
			return
		}
		for shipID := range req.Ships {
			if _, ok := fleet.Ships[shipID]; !ok {
				http.Error(w, "Nave desconocida", http.StatusBadRequest)
				return
			}
		}
		if req.Metal < 0 || req.Crystal < 0 || req.Deuterium < 0 {
			http.Error(w, "Carga inválida", http.StatusBadRequest)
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
			http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			return
		}
		if planet.UserID != userID {
			http.Error(w, "No tienes permiso sobre este planeta", http.StatusForbidden)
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

		// Recursos al día antes de validar y cobrar.
		UpdatePlanetResources(&planet, UserTechs(&user))

		// Naves disponibles en el planeta.
		shipCounts, err := ParseCounts(planet.Ships)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := RemoveCounts(shipCounts, req.Ships); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		cargo := req.Metal + req.Crystal + req.Deuterium
		if cargo > fleet.Capacity(req.Ships) {
			http.Error(w, "Capacidad de carga insuficiente", http.StatusBadRequest)
			return
		}
		if planet.Metal < req.Metal || planet.Crystal < req.Crystal || planet.Deuterium < req.Deuterium {
			http.Error(w, "No tienes esos recursos para cargar", http.StatusBadRequest)
			return
		}

		start := fleet.Position{Galaxy: planet.Galaxy, System: planet.System, Planet: planet.Position}
		target := fleet.Position{Galaxy: req.TargetGalaxy, System: req.TargetSystem, Planet: req.TargetPosition}
		distance := fleet.Distance(start, target)

		techs := fleet.Techs{
			Combustion: user.CombustionTech,
			Impulse:    user.ImpulseMotorTech,
			Hyperspace: user.HyperspaceMotorTech,
		}
		maxSpeed := fleet.MaxFleetSpeed(req.Ships, techs)
		if maxSpeed <= 0 {
			http.Error(w, "La flota seleccionada no puede moverse", http.StatusBadRequest)
			return
		}

		gameSpeed := GameSpeedFactor(fleetSpeed)
		duration := fleet.MissionDuration(float64(req.Speed*10), maxSpeed, distance, gameSpeed, 0)
		fuel := fleet.Consumption(req.Ships, duration, distance, gameSpeed, techs)

		if planet.Deuterium < req.Deuterium+fuel {
			http.Error(w, "Deuterio insuficiente para el viaje", http.StatusBadRequest)
			return
		}

		// El destino debe existir para entregar la carga o combatir.
		// Las misiones de ataque/transporte/espionaje van al planeta; la
		// destrucción va a la luna; la colonización va a una posición libre.
		targetType := 1
		if req.Mission == MissionDestroy {
			targetType = 3
		}

		if req.Mission == MissionExpedition {
			// La expedición va al espacio profundo: no necesita destino.
			if user.ExpeditionTech < 1 {
				http.Error(w, "Necesitas tecnología de expedición (124)", http.StatusBadRequest)
				return
			}
		} else if req.Mission == MissionColonize {
			var occupied bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM planets
				WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = 1)`,
				req.TargetGalaxy, req.TargetSystem, req.TargetPosition).Scan(&occupied)
			if err != nil {
				http.Error(w, "Error al consultar el destino", http.StatusInternalServerError)
				return
			}
			if occupied {
				http.Error(w, "La posición ya está ocupada", http.StatusBadRequest)
				return
			}
			if !colonize.PositionAllowed(req.TargetPosition, user.ExpeditionTech) {
				http.Error(w, "Tu tecnología de expedición no permite colonizar esa posición", http.StatusBadRequest)
				return
			}
			var planetCount int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM planets WHERE user_id = $1 AND planet_type = 1`, userID).
				Scan(&planetCount); err != nil {
				http.Error(w, "Error al contar tus planetas", http.StatusInternalServerError)
				return
			}
			if planetCount >= colonize.MaxPlanetsFor(user.ExpeditionTech) {
				http.Error(w, "Has alcanzado el máximo de planetas para tu tecnología de expedición", http.StatusBadRequest)
				return
			}
		} else {
			var targetPlanetID, targetOwnerID int64
			err = tx.QueryRow(ctx, `SELECT id, user_id FROM planets WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = $4`,
				req.TargetGalaxy, req.TargetSystem, req.TargetPosition, targetType).Scan(&targetPlanetID, &targetOwnerID)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "El destino no existe", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Error al consultar el destino", http.StatusInternalServerError)
				return
			}
			if (req.Mission == MissionAttack || req.Mission == MissionDestroy) && targetOwnerID == userID {
				http.Error(w, "No puedes atacar tu propio planeta o luna", http.StatusBadRequest)
				return
			}
			if req.Mission == MissionDeploy && targetOwnerID != userID {
				http.Error(w, "Solo puedes desplegar naves a un planeta propio", http.StatusForbidden)
				return
			}
		}

		planet.Metal -= req.Metal
		planet.Crystal -= req.Crystal
		planet.Deuterium -= req.Deuterium + fuel

		shipsJSON, err := EncodeCounts(shipCounts)
		if err != nil {
			http.Error(w, "Error al serializar las naves", http.StatusInternalServerError)
			return
		}
		fleetShipsJSON, err := EncodeCounts(req.Ships)
		if err != nil {
			http.Error(w, "Error al serializar la flota", http.StatusInternalServerError)
			return
		}

		arrivalAt := time.Now().Add(time.Duration(duration * float64(time.Second)))

		var fleetID int64
		err = tx.QueryRow(ctx, `INSERT INTO fleets
			(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
			 ships, metal, crystal, deuterium, arrival_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
			userID, planet.ID, req.TargetGalaxy, req.TargetSystem, req.TargetPosition, req.Mission,
			fleetShipsJSON, req.Metal, req.Crystal, req.Deuterium, arrivalAt).Scan(&fleetID)
		if err != nil {
			http.Error(w, "Error al crear la flota", http.StatusInternalServerError)
			return
		}

		_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
			VALUES ($1, $2, 'fleet_arrive', jsonb_build_object('fleet_id', $3), $4)`,
			userID, planet.ID, fleetID, arrivalAt)
		if err != nil {
			http.Error(w, "Error al programar la llegada de la flota", http.StatusInternalServerError)
			return
		}

		if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar los recursos", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1 WHERE id = $2`, shipsJSON, planet.ID); err != nil {
			http.Error(w, "Error al guardar las naves", http.StatusInternalServerError)
			return
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la flota", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"fleet_id":         fleetID,
			"arrival_at":       arrivalAt,
			"duration_seconds": duration,
			"distance":         distance,
			"fuel":             fuel,
		})
	}
}

// FleetsHandler lista las flotas activas (en vuelo) del usuario.
func FleetsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No se pudo obtener el ID de usuario del token", http.StatusInternalServerError)
			return
		}

		rows, err := dbpool.Query(r.Context(), `SELECT id, start_planet_id, target_galaxy,
			target_system, target_position, mission, ships, metal, crystal, deuterium,
			departure_at, arrival_at, return_at, status
			FROM fleets WHERE user_id = $1 AND status <> 'done' ORDER BY id`, userID)
		if err != nil {
			http.Error(w, "Error al consultar las flotas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type fleetView struct {
			ID             int64           `json:"id"`
			StartPlanetID  int64           `json:"start_planet_id"`
			TargetGalaxy   int             `json:"target_galaxy"`
			TargetSystem   int             `json:"target_system"`
			TargetPosition int             `json:"target_position"`
			Mission        int             `json:"mission"`
			Ships          json.RawMessage `json:"ships"`
			Metal          float64         `json:"metal"`
			Crystal        float64         `json:"crystal"`
			Deuterium      float64         `json:"deuterium"`
			DepartureAt    time.Time       `json:"departure_at"`
			ArrivalAt      time.Time       `json:"arrival_at"`
			ReturnAt       *time.Time      `json:"return_at"`
			Status         string          `json:"status"`
		}

		fleets := make([]fleetView, 0)
		for rows.Next() {
			var (
				f     fleetView
				ships string
			)
			if err := rows.Scan(&f.ID, &f.StartPlanetID, &f.TargetGalaxy, &f.TargetSystem,
				&f.TargetPosition, &f.Mission, &ships, &f.Metal, &f.Crystal, &f.Deuterium,
				&f.DepartureAt, &f.ArrivalAt, &f.ReturnAt, &f.Status); err != nil {
				http.Error(w, "Error al leer las flotas", http.StatusInternalServerError)
				return
			}
			f.Ships = json.RawMessage(ships)
			fleets = append(fleets, f)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer las flotas", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(fleets)
	}
}
