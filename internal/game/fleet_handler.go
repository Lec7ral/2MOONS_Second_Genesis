package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/colonize"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/push"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Misiones de flota soportadas.
const (
	MissionAttack     = 1
	MissionACS        = 2
	MissionTransport  = 3
	MissionDeploy     = 4
	MissionStay       = 5
	MissionSpy        = 6
	MissionColonize   = 7
	MissionRecycle    = 8
	MissionDestroy    = 9
	MissionMIP        = 10
	MissionFoundDM    = 11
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
	ACSGroup       int64         `json:"acs_group"`
}

// GameSpeedFactor convierte fleet_speed en el factor del original (fleet_speed/2500).
func GameSpeedFactor(fleetSpeed float64) float64 {
	if fleetSpeed <= 0 {
		return 1
	}
	return fleetSpeed / 2500
}

// SendFleetHandler envía una flota desde un planeta hacia un destino.
func SendFleetHandler(dbpool *pgxpool.Pool, hub *ws.Hub, pm *push.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		var alertTargetID int64
		var alertArrival time.Time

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

		s := config.SettingsSnapshot()
		missionModules := map[int]int{
			MissionAttack: 1, MissionACS: 42, MissionTransport: 34, MissionDeploy: 34,
			MissionStay: 36, MissionSpy: 24, MissionColonize: 35, MissionRecycle: 32,
			MissionDestroy: 29, MissionMIP: 40, MissionFoundDM: 31, MissionExpedition: 30,
		}
		if mod, ok := missionModules[req.Mission]; ok {
			var level int
			_ = dbpool.QueryRow(ctx, `SELECT auth_level FROM users WHERE id = $1`, userID).Scan(&level)
			if !config.IsModuleEnabled(s, mod, level >= 2) {
				http.Error(w, "Misión desactivada por administración", http.StatusForbidden)
				return
			}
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
			req.Mission != MissionACS &&
			req.Mission != MissionSpy && req.Mission != MissionDestroy &&
			req.Mission != MissionColonize && req.Mission != MissionDeploy &&
			req.Mission != MissionRecycle && req.Mission != MissionExpedition &&
			req.Mission != MissionStay && req.Mission != MissionMIP &&
			req.Mission != MissionFoundDM {
			http.Error(w, "Misión no soportada", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionACS && req.ACSGroup <= 0 {
			http.Error(w, "La misión ACS requiere un grupo (acs_group)", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionFoundDM {
			if len(req.Ships) != 1 || req.Ships[220] <= 0 {
				http.Error(w, "El buscador de materia oscura requiere únicamente la nave 220", http.StatusBadRequest)
				return
			}
			var dmSent int
			if err := dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM fleets WHERE user_id = $1 AND mission = 11 AND departure_at > NOW() - INTERVAL '1 day'`, userID).
				Scan(&dmSent); err == nil && dmSent >= config.SettingsSnapshot().MaxDMMissions {
				http.Error(w, "Límite diario de misiones de materia oscura alcanzado", http.StatusTooManyRequests)
				return
			}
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
		if (req.Ships[502] > 0 || req.Ships[503] > 0) && req.Mission != MissionMIP {
			http.Error(w, "Los misiles solo pueden lanzarse con la misión de ataque con misiles", http.StatusBadRequest)
			return
		}
		if req.Mission == MissionMIP {
			if req.Ships[503] == 0 {
				http.Error(w, "El lanzamiento de misiles requiere misiles interplanetarios (503)", http.StatusBadRequest)
				return
			}
			for id := range req.Ships {
				if id != 503 {
					http.Error(w, "Un misil interplanetario no puede viajar con naves", http.StatusBadRequest)
					return
				}
			}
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

		gameSpeed := GameSpeedFactor(config.SettingsSnapshot().FleetSpeed)
		duration := fleet.MissionDuration(float64(req.Speed*10), maxSpeed, distance, gameSpeed, 0)
		fuel := fleet.Consumption(req.Ships, duration, distance, gameSpeed, techs)

		// Las misiones de ataque/transporte/espionaje van al planeta; la
		// destrucción va a la luna; la colonización va a una posición libre.
		targetType := 1
		if req.Mission == MissionDestroy || req.Mission == MissionFoundDM {
			targetType = 3
		}

		// Pactos diplomáticos aceptados bloquean ataques entre alianzas aliadas.
		if (req.Mission == MissionAttack || req.Mission == MissionACS || req.Mission == MissionDestroy || req.Mission == MissionMIP) &&
			user.AllianceID != nil {
			var targetAlliance *int64
			if err := tx.QueryRow(ctx, `SELECT u.alliance_id FROM planets p JOIN users u ON u.id = p.user_id
				WHERE p.galaxy = $1 AND p.system = $2 AND p.position = $3 AND p.planet_type = $4`,
				req.TargetGalaxy, req.TargetSystem, req.TargetPosition, targetType).Scan(&targetAlliance);
				err == nil && targetAlliance != nil && *targetAlliance != *user.AllianceID {
				if blocked, _ := allianceDiplomacyBlocksAttack(ctx, tx, *user.AllianceID, *targetAlliance); blocked {
					http.Error(w, "Pacto diplomático activo: no puedes atacar a esta alianza", http.StatusForbidden)
					return
				}
			}
		}

		if planet.Deuterium < req.Deuterium+fuel {
			http.Error(w, "Deuterio insuficiente para el viaje", http.StatusBadRequest)
			return
		}

		// El destino debe existir para entregar la carga o combatir.
		var acsGroupArrival *time.Time
		var commandCost float64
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
			if planetCount >= colonize.MaxPlanetsForWith(user.ExpeditionTech, config.SettingsSnapshot().MaxPlanets) {
				http.Error(w, "Has alcanzado el máximo de planetas para tu tecnología de expedición", http.StatusBadRequest)
				return
			}
		} else {
			var targetPlanetID, targetOwnerID int64
			var targetOwnerName string
			err = tx.QueryRow(ctx, `SELECT p.id, p.user_id, u.username FROM planets p
				JOIN users u ON u.id = p.user_id
				WHERE p.galaxy = $1 AND p.system = $2 AND p.position = $3 AND p.planet_type = $4`,
				req.TargetGalaxy, req.TargetSystem, req.TargetPosition, targetType).Scan(&targetPlanetID, &targetOwnerID, &targetOwnerName)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "El destino no existe", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Error al consultar el destino", http.StatusInternalServerError)
				return
			}
			if targetOwnerName == RenegadeUser {
				era, _, s := currentEra(ctx, dbpool)
				if s.EraEnabled && era < 2 {
					var difficulty int
					if err := tx.QueryRow(ctx, `SELECT difficulty FROM pve_targets WHERE planet_id = $1`, targetPlanetID).
						Scan(&difficulty); err == nil && difficulty >= era2PveDifficulty {
						http.Error(w, "Las Ruinas Antiguas se desbloquean en la Era 2", http.StatusForbidden)
						return
					}
				}
			}
			if (req.Mission == MissionAttack || req.Mission == MissionACS || req.Mission == MissionDestroy || req.Mission == MissionMIP) {
				s := config.SettingsSnapshot()
				var targetRole int
				if err := tx.QueryRow(ctx, `SELECT auth_level FROM users WHERE id = $1`, targetOwnerID).Scan(&targetRole); err == nil {
					if targetRole == 2 && !s.AdmAttack {
						http.Error(w, "No puedes atacar a un administrador", http.StatusForbidden)
						return
					}
				}
				// CheckNoobProtec exacto del original (umbral de puntos noobprotectiontime,
				// multiplicador noobprotectionmulti, inactividad INACTIVE=7d).
				if s.NoobProtection && s.NoobProtectionTime > 0 && s.NoobProtectionMulti > 0 {
					var lastLogin time.Time
					var banned bool
					if err := tx.QueryRow(ctx, `SELECT last_login, banned FROM users WHERE id = $1`, targetOwnerID).
						Scan(&lastLogin, &banned); err == nil && !banned && time.Since(lastLogin) <= 604800*time.Second {
						attackerPoints, _ := userPoints(ctx, dbpool, userID)
						targetPoints, _ := userPoints(ctx, dbpool, targetOwnerID)
						noob := targetPoints <= int64(s.NoobProtectionTime) &&
							attackerPoints > targetPoints*int64(s.NoobProtectionMulti)
						strong := attackerPoints < int64(s.NoobProtectionTime) &&
							attackerPoints*int64(s.NoobProtectionMulti) < targetPoints
						if noob || strong {
							http.Error(w, "Protección de novatos activa", http.StatusForbidden)
							return
						}
					}
				}
			}
			if (req.Mission == MissionAttack || req.Mission == MissionACS || req.Mission == MissionDestroy || req.Mission == MissionMIP) && targetOwnerID == userID {
				http.Error(w, "No puedes atacar tu propio planeta o luna", http.StatusBadRequest)
				return
			}
			if req.Mission == MissionFoundDM {
				if targetOwnerID != userID {
					http.Error(w, "El buscador de materia oscura solo puede enviarse a tu propia luna", http.StatusForbidden)
					return
				}
				if !planet.IsMoon && targetPlanetID != 0 {
					// El destino debe ser una luna propia.
				}
			}
			if req.Mission == MissionACS {
				var gGalaxy, gSystem, gPosition, gType int
				var gArrival time.Time
				err = tx.QueryRow(ctx, `SELECT target_galaxy, target_system, target_position,
					target_planet_type, arrival_at FROM fleet_groups WHERE id = $1 FOR UPDATE`, req.ACSGroup).
					Scan(&gGalaxy, &gSystem, &gPosition, &gType, &gArrival)
				if errors.Is(err, pgx.ErrNoRows) {
					http.Error(w, "Grupo ACS no encontrado", http.StatusNotFound)
					return
				}
				if err != nil {
					http.Error(w, "Error al consultar el grupo ACS", http.StatusInternalServerError)
					return
				}
				if gGalaxy != req.TargetGalaxy || gSystem != req.TargetSystem ||
					gPosition != req.TargetPosition || gType != targetType {
					http.Error(w, "El destino no coincide con el grupo ACS", http.StatusBadRequest)
					return
				}
				acsGroupArrival = &gArrival
			}
			if req.Mission == MissionDeploy && targetOwnerID != userID {
				http.Error(w, "Solo puedes desplegar naves a un planeta propio", http.StatusForbidden)
				return
			}
			if req.Mission == MissionStay && targetOwnerID != userID {
				var sameAlliance bool
				if err := tx.QueryRow(ctx, `SELECT u.alliance_id IS NOT NULL AND u.alliance_id = $1
					FROM users u WHERE u.id = $2`, user.AllianceID, targetOwnerID).Scan(&sameAlliance); err != nil {
					http.Error(w, "Error al verificar la alianza", http.StatusInternalServerError)
					return
				}
				if !sameAlliance {
					http.Error(w, "Solo puedes estacionar en planetas propios o de tu alianza", http.StatusForbidden)
					return
				}
			}
			if req.Mission == MissionMIP && (planet.MissileSilo < 4 || user.ImpulseMotorTech < 1) {
				http.Error(w, "Se requiere silo nivel 4 y motor de impulso 1", http.StatusBadRequest)
				return
			}
			if req.Mission == MissionMIP {
				// GalaxyRows::inMissileRange / FleetFunctions::getMissileRange del original.
				missileRange := max(user.ImpulseMotorTech*5-1, 0)
				diff := req.TargetSystem - planet.System
				if diff < 0 {
					diff = -diff
				}
				if req.TargetGalaxy != planet.Galaxy || diff > missileRange {
					http.Error(w, "Objetivo fuera del alcance de los misiles", http.StatusForbidden)
					return
				}
			}
			// Puntos de Comando (GDD): PVP cuesta 2 PC y espiar 0,5 PC.
			if targetOwnerName != "Renegados" && targetOwnerID != userID {
				switch req.Mission {
				case MissionAttack, MissionACS:
					commandCost = 2
				case MissionSpy:
					commandCost = 0.5
				}
			}
			// Alerta en tiempo real al defensor (PWA/push del GDD).
			if (req.Mission == MissionAttack || req.Mission == MissionACS || req.Mission == MissionDestroy || req.Mission == MissionMIP) &&
				targetOwnerID != userID && targetOwnerName != "Renegados" {
				alertTargetID = targetOwnerID
			}
			if commandCost > 0 && user.CommandPoints < commandCost {
				http.Error(w, "Puntos de Comando insuficientes", http.StatusBadRequest)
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
		alertArrival = arrivalAt
		if req.Mission == MissionACS && acsGroupArrival != nil {
			if acsGroupArrival.Before(time.Now()) {
				acsGroupArrival = &arrivalAt
			} else {
				arrivalAt = *acsGroupArrival
			}
		}
		var fleetGroup *int64
		if req.Mission == MissionACS {
			g := req.ACSGroup
			fleetGroup = &g
		}
		if commandCost > 0 {
			if _, err := tx.Exec(ctx, `UPDATE users SET command_points = GREATEST(0, command_points - $1) WHERE id = $2`,
				commandCost, userID); err != nil {
				http.Error(w, "Error al descontar los Puntos de Comando", http.StatusInternalServerError)
				return
			}
		}

		if fleetGroup != nil {
			s := config.SettingsSnapshot()
			var inGroup int
			if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM fleets WHERE fleet_group = $1 AND status = 'outbound'`,
				*fleetGroup).Scan(&inGroup); err == nil && inGroup >= s.MaxFleetsPerACS {
				http.Error(w, "El grupo ACS alcanzó el máximo de flotas", http.StatusConflict)
				return
			}
		}
		// GetMaxFleetSlots del original: 1 + computer_tech(108) + bonus factor.
		var activeFleets int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM fleets WHERE user_id = $1 AND status = 'outbound'`,
			userID).Scan(&activeFleets); err == nil && activeFleets >= 1+user.ComputerTech {
			http.Error(w, "Has alcanzado el máximo de flotas simultáneas", http.StatusConflict)
			return
		}

		var fleetID int64
		err = tx.QueryRow(ctx, `INSERT INTO fleets
			(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
			 ships, metal, crystal, deuterium, arrival_at, fleet_group)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`,
			userID, planet.ID, req.TargetGalaxy, req.TargetSystem, req.TargetPosition, req.Mission,
			fleetShipsJSON, req.Metal, req.Crystal, req.Deuterium, arrivalAt, fleetGroup).Scan(&fleetID)
		if err != nil {
			http.Error(w, "Error al crear la flota", http.StatusInternalServerError)
			return
		}
		if req.Mission == MissionACS {
			if _, err := tx.Exec(ctx, `UPDATE fleet_groups SET arrival_at = $1 WHERE id = $2`,
				arrivalAt, req.ACSGroup); err != nil {
				http.Error(w, "Error al actualizar el grupo ACS", http.StatusInternalServerError)
				return
			}
			if _, err := tx.Exec(ctx, `INSERT INTO fleet_group_members (group_id, user_id) VALUES ($1,$2)
				ON CONFLICT DO NOTHING`, req.ACSGroup, userID); err != nil {
				http.Error(w, "Error al unir al grupo ACS", http.StatusInternalServerError)
				return
			}
		}

		_, err = tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
			VALUES ($1, $2, 'fleet_arrive', jsonb_build_object('fleet_id', $3::bigint), $4)`,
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
		if alertTargetID != 0 {
			broadcast(hub, alertTargetID, WebSocketMessage{
				Type: "incoming_attack",
				Payload: map[string]interface{}{
					"arrival_at": alertArrival,
					"galaxy":     req.TargetGalaxy,
					"system":     req.TargetSystem,
					"position":   req.TargetPosition,
					"mission":    req.Mission,
				},
			})
			if pm != nil {
				body := fmt.Sprintf("Flota enemiga en camino a [%d:%d:%d] · impacto en %s",
					req.TargetGalaxy, req.TargetSystem, req.TargetPosition,
					alertArrival.Format(time.RFC3339))
				go func() {
					pushCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
					defer cancel()
					NotifyUser(pushCtx, dbpool, pm, alertTargetID, "¡Alerta roja: ataque inminente!", body)
				}()
			}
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
