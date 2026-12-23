package game

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"math/rand"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/colonize"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/combat"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/expedition"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/moon"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/spy"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// fleetRow son los datos de una flota en vuelo.
type fleetRow struct {
	ID             int64
	UserID         int64
	StartPlanetID  int64
	TargetGalaxy   int
	TargetSystem   int
	TargetPosition int
	Mission        int
	Ships          string
	Metal          float64
	Crystal        float64
	Deuterium      float64
	DepartureAt    time.Time
	ArrivalAt      time.Time
	ReturnDuration *float64
	FleetGroup     *int64
}

// completeFleetArrival resuelve la misión en el destino y programa el regreso.
func completeFleetArrival(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		FleetID int64 `json:"fleet_id"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return nil, err
	}

	var f fleetRow
	err := tx.QueryRow(ctx, `SELECT id, user_id, start_planet_id, target_galaxy, target_system,
		target_position, mission, ships, metal, crystal, deuterium, departure_at, arrival_at, return_duration, fleet_group
		FROM fleets WHERE id = $1 AND status = 'outbound' FOR UPDATE`, payload.FleetID).
		Scan(&f.ID, &f.UserID, &f.StartPlanetID, &f.TargetGalaxy, &f.TargetSystem,
			&f.TargetPosition, &f.Mission, &f.Ships, &f.Metal, &f.Crystal, &f.Deuterium,
			&f.DepartureAt, &f.ArrivalAt, &f.ReturnDuration, &f.FleetGroup)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // flota ya procesada o eliminada
	}
	if err != nil {
		return nil, err
	}

	var message *WebSocketMessage

	switch f.Mission {
	case MissionAttack, MissionACS, MissionDestroy:
		msg, destroyed, err := resolveAttack(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil // sin naves no hay regreso
		}
		message = msg
	case MissionFoundDM:
		msg, destroyed, err := resolveFoundDM(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionSpy:
		msg, destroyed, err := resolveSpy(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionColonize:
		msg, destroyed, err := resolveColonization(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionDeploy, MissionStay:
		msg, destroyed, err := resolveDeploy(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionRecycle:
		msg, destroyed, err := resolveRecycle(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionMIP:
		msg, destroyed, err := resolveMIP(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	case MissionExpedition:
		msg, destroyed, err := resolveExpedition(ctx, tx, &f)
		if err != nil {
			return nil, err
		}
		if destroyed {
			return msg, nil
		}
		message = msg
	default:
		// Transporte: entregar la carga al destino y vaciar la bodega.
		var targetPlanetID int64
		err := tx.QueryRow(ctx, `SELECT id FROM planets WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = 1`,
			f.TargetGalaxy, f.TargetSystem, f.TargetPosition).Scan(&targetPlanetID)
		switch {
		case err == nil:
			if _, err := tx.Exec(ctx, `UPDATE planets SET metal = metal + $1, crystal = crystal + $2,
				deuterium = deuterium + $3 WHERE id = $4`,
				f.Metal, f.Crystal, f.Deuterium, targetPlanetID); err != nil {
				return nil, err
			}
			if _, err := tx.Exec(ctx, `UPDATE fleets SET metal = 0, crystal = 0, deuterium = 0 WHERE id = $1`, f.ID); err != nil {
				return nil, err
			}
			f.Metal, f.Crystal, f.Deuterium = 0, 0, 0
		case errors.Is(err, pgx.ErrNoRows):
			log.Printf("Fleet: el destino de la flota %d ya no existe; la carga se pierde", f.ID)
		default:
			return nil, err
		}
		message = &WebSocketMessage{
			Type: "fleet_arrived",
			Payload: map[string]interface{}{
				"fleet_id":         f.ID,
				"target_planet_id": targetPlanetID,
			},
		}
	}

	// Regreso con la duración de ida, o con la duración ajustada por una expedición.
	returnSeconds := f.ArrivalAt.Sub(f.DepartureAt).Seconds()
	if f.ReturnDuration != nil && *f.ReturnDuration > 0 {
		returnSeconds = *f.ReturnDuration
	}
	returnAt := time.Now().Add(time.Duration(returnSeconds * float64(time.Second)))
	if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'returning', return_at = $1 WHERE id = $2`,
		returnAt, f.ID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
		VALUES ($1, $2, 'fleet_return', jsonb_build_object('fleet_id', $3::bigint), $4)`,
		f.UserID, f.StartPlanetID, f.ID, returnAt); err != nil {
		return nil, err
	}

	return message, nil
}

// loadCombatTechs devuelve las tecnologías y el bono de oficiales que afectan al combate.
func loadCombatTechs(ctx context.Context, tx pgx.Tx, userID int64) (military, defence, shield int, attackBonus float64, err error) {
	var officersRaw string
	err = tx.QueryRow(ctx, `SELECT military_tech, defence_tech, shield_tech, officers FROM users WHERE id = $1`, userID).
		Scan(&military, &defence, &shield, &officersRaw)
	if err != nil {
		return
	}
	attackBonus = officier.Compute(parseOfficers(officersRaw)).AttackBonus
	return
}

func applyCombatTechs(side *combat.Side, military, defence, shield int, bonus float64) {
	side.Weapons = 1 + 0.1*float64(military) + bonus
	side.Shields = 1 + 0.1*float64(defence) + bonus
	side.Armour = 1 + 0.1*float64(shield)
}

// resolveAttack resuelve la batalla contra el planeta (o luna) objetivo.
// Devuelve el mensaje para el atacante y si la flota quedó destruida (sin regreso).
func resolveAttack(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	targetType := 1
	if f.Mission == MissionDestroy {
		targetType = 3
	}
	rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets
		WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = $4 FOR UPDATE`,
		f.TargetGalaxy, f.TargetSystem, f.TargetPosition, targetType)
	if err != nil {
		return nil, false, err
	}
	target, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil // destino destruido: la flota vuelve sin pelear
	}
	if err != nil {
		return nil, false, err
	}

	attackerShips, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	// ACS: combina todas las flotas del grupo en una sola batalla y elimina el
	// grupo, igual que MissionCaseAttack del original. Los supervivientes
	// regresan con la flota que resolvió el ataque.
	// ponytail: los supervivientes de flotas aliadas se consolidan en la flota
	// que dispara la resolución; repartirlos por flota si se necesita.
	acsGroup := int64(0)
	if f.Mission == MissionACS && f.FleetGroup != nil {
		acsGroup = *f.FleetGroup
		groupRows, err := tx.Query(ctx, `SELECT id, ships, metal, crystal, deuterium FROM fleets
			WHERE fleet_group = $1 AND id <> $2 AND status = 'outbound' FOR UPDATE`, acsGroup, f.ID)
		if err != nil {
			return nil, false, err
		}
		var otherIDs []int64
		for groupRows.Next() {
			var otherID int64
			var otherShips string
			var om, oc, od float64
			if err := groupRows.Scan(&otherID, &otherShips, &om, &oc, &od); err != nil {
				groupRows.Close()
				return nil, false, err
			}
			parsed, err := ParseCounts(otherShips)
			if err != nil {
				groupRows.Close()
				return nil, false, err
			}
			attackerShips = MergeCounts(attackerShips, parsed)
			f.Metal += om
			f.Crystal += oc
			f.Deuterium += od
			otherIDs = append(otherIDs, otherID)
		}
		groupRows.Close()
		for _, otherID := range otherIDs {
			if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'done' WHERE id = $1`, otherID); err != nil {
				return nil, false, err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM events WHERE type = 'fleet_arrive'
				AND payload->>'fleet_id' = $1`, strconv.FormatInt(otherID, 10)); err != nil {
				return nil, false, err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM fleet_groups WHERE id = $1`, acsGroup); err != nil {
			return nil, false, err
		}
		if _, err := tx.Exec(ctx, `UPDATE fleets SET fleet_group = NULL WHERE id = $1`, f.ID); err != nil {
			return nil, false, err
		}
	}
	defenderShips, err := ParseCounts(target.Ships)
	if err != nil {
		return nil, false, err
	}
	defenderDefenses, err := ParseCounts(target.Defenses)
	if err != nil {
		return nil, false, err
	}

	attackerMilitary, attackerDefence, attackerShield, attackerBonus, err := loadCombatTechs(ctx, tx, f.UserID)
	if err != nil {
		return nil, false, err
	}
	defenderMilitary, defenderDefence, defenderShield, defenderBonus, err := loadCombatTechs(ctx, tx, target.UserID)
	if err != nil {
		return nil, false, err
	}

	attackerSide := combat.NewSide(attackerShips)
	applyCombatTechs(&attackerSide, attackerMilitary, attackerDefence, attackerShield, attackerBonus)

	defenderSide := combat.NewSide(MergeCounts(defenderShips, defenderDefenses))
	applyCombatTechs(&defenderSide, defenderMilitary, defenderDefence, defenderShield, defenderBonus)

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	cs := config.SettingsSnapshot()
	combatCfg := combat.Config{
		MaxRounds:           6,
		DebrisFactorFleet:   cs.FleetCdr / 100,
		DebrisFactorDefense: cs.DefsCdr / 100,
	}
	result := combat.Resolve(attackerSide, defenderSide, combatCfg, rng)

	// Separar supervivientes del defensor en naves y defensas.
	survivorShips := make(map[int]int64)
	survivorDefenses := make(map[int]int64)
	for id, count := range result.DefenderSurvivors {
		if id < 300 {
			survivorShips[id] = count
		} else {
			survivorDefenses[id] = count
		}
	}
	survivorShipsJSON, err := EncodeCounts(survivorShips)
	if err != nil {
		return nil, false, err
	}
	survivorDefensesJSON, err := EncodeCounts(survivorDefenses)
	if err != nil {
		return nil, false, err
	}

	// Botín: hasta el 50% de cada recurso y la capacidad de carga restante.
	capacity := fleet.Capacity(result.AttackerSurvivors) - (f.Metal + f.Crystal + f.Deuterium)
	if capacity < 0 {
		capacity = 0
	}
	lootMetal, lootCrystal, lootDeuterium := 0.0, 0.0, 0.0
	if capacity > 0 {
		take := func(have float64) float64 {
			want := math.Min(have*0.5, capacity)
			capacity -= want
			return want
		}
		lootMetal = take(target.Metal)
		lootCrystal = take(target.Crystal)
		lootDeuterium = take(target.Deuterium)
	}

	debrisMetal := result.AttackerDebris.Metal + result.DefenderDebris.Metal
	debrisCrystal := result.AttackerDebris.Crystal + result.DefenderDebris.Crystal

	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, defenses = $2,
		debris_metal = debris_metal + $3, debris_crystal = debris_crystal + $4,
		metal = metal - $5, crystal = crystal - $6, deuterium = deuterium - $7
		WHERE id = $8`,
		survivorShipsJSON, survivorDefensesJSON, debrisMetal, debrisCrystal,
		lootMetal, lootCrystal, lootDeuterium, target.ID); err != nil {
		return nil, false, err
	}

	// Luna: puede formarse tras una batalla en un planeta.
	s := config.SettingsSnapshot()
	moonChance := 0.0
	var createdMoonID int64
	if s.DebrisMoon && (f.Mission == MissionAttack || f.Mission == MissionACS) && target.IDLuna == nil && !target.IsMoon {
		moonChance = moon.CreateChance(debrisMetal+debrisCrystal, s.MoonFactor, s.MoonChance)
		if float64(rng.Intn(100)+1) <= moonChance {
			moonDiameter := moon.Diameter(moonChance, rng)
			err = tx.QueryRow(ctx, `INSERT INTO planets
				(user_id, name, is_moon, galaxy, system, position, planet_type, diameter, field_max, temp_min, temp_max)
				VALUES ($1, 'Luna', TRUE, $2, $3, $4, 3, $5, 1, $6, $7) RETURNING id`,
				target.UserID, target.Galaxy, target.System, target.Position, moonDiameter,
				target.TempMin-25, target.TempMax-25).Scan(&createdMoonID)
			if err != nil {
				return nil, false, err
			}
			if _, err := tx.Exec(ctx, `UPDATE planets SET id_luna = $1 WHERE id = $2`, createdMoonID, target.ID); err != nil {
				return nil, false, err
			}
		}
	}

	// Destrucción de luna con estrellas de la muerte.
	moonDestroyChance := 0.0
	fleetDestroyChance := 0.0
	moonDestroyed := false
	attackerFleetDestroyed := false
	if f.Mission == MissionDestroy {
		moonDestroyChance = moon.DestroyChance(float64(target.Diameter), result.AttackerSurvivors[214])
		fleetDestroyChance = moon.FleetDestroyChance(float64(target.Diameter))
		if result.Winner == "attacker" {
			if float64(rng.Intn(100)+1) <= moonDestroyChance {
				if _, err := tx.Exec(ctx, `UPDATE planets SET id_luna = NULL WHERE id_luna = $1`, target.ID); err != nil {
					return nil, false, err
				}
				if _, err := tx.Exec(ctx, `DELETE FROM planets WHERE id = $1`, target.ID); err != nil {
					return nil, false, err
				}
				moonDestroyed = true
			}
			if float64(rng.Intn(100)+1) <= fleetDestroyChance {
				attackerFleetDestroyed = true
			}
		}
	}

	attackerSurvivorsJSON, err := EncodeCounts(result.AttackerSurvivors)
	if err != nil {
		return nil, false, err
	}

	// Recompensa PVE: aleaciones y respawn del objetivo Renegado.
	pveAlloys, pveRespawnAt, err := pveReward(ctx, tx, target.ID, f.UserID,
		result.Winner == "attacker", len(result.DefenderSurvivors) == 0)
	if err != nil {
		return nil, false, err
	}

	cargoMetal := f.Metal + lootMetal
	cargoCrystal := f.Crystal + lootCrystal
	cargoDeuterium := f.Deuterium + lootDeuterium

	payload := map[string]interface{}{
		"fleet_id":             f.ID,
		"target_planet_id":     target.ID,
		"winner":               result.Winner,
		"rounds":               result.Rounds,
		"attacker_survivors":   result.AttackerSurvivors,
		"defender_survivors":   result.DefenderSurvivors,
		"debris":               combat.Debris{Metal: debrisMetal, Crystal: debrisCrystal},
		"loot":                 map[string]float64{"metal": lootMetal, "crystal": lootCrystal, "deuterium": lootDeuterium},
		"moon_chance":          moonChance,
		"moon_created":         createdMoonID,
		"moon_destroy_chance":  moonDestroyChance,
		"moon_destroyed":       moonDestroyed,
		"fleet_destroy_chance": fleetDestroyChance,
		"fleet_destroyed":      attackerFleetDestroyed,
		"pve_alloys":           pveAlloys,
		"pve_respawn_at":       pveRespawnAt,
		"acs_group":            acsGroup,
	}
	message := &WebSocketMessage{Type: "attack_resolved", Payload: payload}

	// Guardar el informe de batalla para el atacante.
	reportJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, false, err
	}
	var reportPlanetID any = target.ID
	if moonDestroyed {
		reportPlanetID = nil // la luna ya no existe: no romper la FK
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'battle', $2, $3)`, f.UserID, reportPlanetID, string(reportJSON)); err != nil {
		return nil, false, err
	}

	// Salón de batalla (topkb): solo ataques a planeta, con unidades perdidas.
	if f.Mission == MissionAttack || f.Mission == MissionACS {
		var attackerName, defenderName string
		_ = tx.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, f.UserID).Scan(&attackerName)
		_ = tx.QueryRow(ctx, `SELECT username FROM users WHERE id = $1`, target.UserID).Scan(&defenderName)
		var lostUnits int64
		for _, n := range result.AttackerLost {
			lostUnits += n
		}
		for _, n := range result.DefenderLost {
			lostUnits += n
		}
		resultChar := "l"
		switch result.Winner {
		case "attacker":
			resultChar = "w"
		case "draw":
			resultChar = "r"
		}
		if _, err := tx.Exec(ctx, `INSERT INTO battle_hall
			(attacker_id, attacker_name, defender_id, defender_name, target_planet_id, units, result)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			f.UserID, attackerName, target.UserID, defenderName, target.ID, float64(lostUnits), resultChar); err != nil {
			return nil, false, err
		}
	}

	if len(result.AttackerSurvivors) == 0 || attackerFleetDestroyed {
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, metal = $2, crystal = $3,
			deuterium = $4, status = 'done' WHERE id = $5`,
			attackerSurvivorsJSON, cargoMetal, cargoCrystal, cargoDeuterium, f.ID); err != nil {
			return nil, false, err
		}
		return message, true, nil
	}

	if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, metal = $2, crystal = $3, deuterium = $4 WHERE id = $5`,
		attackerSurvivorsJSON, cargoMetal, cargoCrystal, cargoDeuterium, f.ID); err != nil {
		return nil, false, err
	}
	return message, false, nil
}

// resolveSpy resuelve una misión de espionaje: genera el informe, comprueba la
// detección y destruye las sondas si el defensor las detecta.
func resolveSpy(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	senderRows, err := tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, f.UserID)
	if err != nil {
		return nil, false, err
	}
	senderUser, err := pgx.CollectOneRow(senderRows, pgx.RowToStructByName[models.User])
	if err != nil {
		return nil, false, err
	}

	rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets
		WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = 1 FOR UPDATE`,
		f.TargetGalaxy, f.TargetSystem, f.TargetPosition)
	if err != nil {
		return nil, false, err
	}
	target, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil // destino destruido
	}
	if err != nil {
		return nil, false, err
	}

	rows, err = tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, target.UserID)
	if err != nil {
		return nil, false, err
	}
	targetUser, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
	if err != nil {
		return nil, false, err
	}

	UpdatePlanetResources(&target, UserTechs(&targetUser))

	fleetShips, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	probes := fleetShips[210]
	if probes <= 0 {
		return nil, false, nil
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := spy.Resolve(spy.Params{
		Probes:        probes,
		SenderSpyTech: senderUser.SpyTech,
		TargetSpyTech: targetUser.SpyTech,
	}, rng)

	report := buildSpyReport(&target, &targetUser, result.Visibility, result.Detected)
	reportJSON, err := json.Marshal(report)
	if err != nil {
		return nil, false, err
	}

	var reportID int64
	if err := tx.QueryRow(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'spy', $2, $3) RETURNING id`,
		f.UserID, target.ID, string(reportJSON)).Scan(&reportID); err != nil {
		return nil, false, err
	}

	if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&target)...); err != nil {
		return nil, false, err
	}

	message := &WebSocketMessage{
		Type: "spy_report",
		Payload: map[string]interface{}{
			"report_id": reportID,
			"detected":  result.Detected,
			"report":    report,
		},
	}

	if !result.Detected {
		return message, false, nil
	}

	// Detectadas: las sondas se destruyen y dejan escombros en el destino.
	delete(fleetShips, 210)
	remainingJSON, err := EncodeCounts(fleetShips)
	if err != nil {
		return nil, false, err
	}
	// Coste de cristal de las sondas (1000) por el factor de escombros.
	probeDebris := 1000 * float64(probes) * (config.SettingsSnapshot().FleetCdr / 100)
	if _, err := tx.Exec(ctx, `UPDATE planets SET debris_crystal = debris_crystal + $1 WHERE id = $2`,
		probeDebris, target.ID); err != nil {
		return nil, false, err
	}

	if len(fleetShips) == 0 {
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, status = 'done' WHERE id = $2`,
			remainingJSON, f.ID); err != nil {
			return nil, false, err
		}
		return message, true, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1 WHERE id = $2`, remainingJSON, f.ID); err != nil {
		return nil, false, err
	}
	f.Ships = remainingJSON
	return message, false, nil
}

// resolveColonization funda una colonia si la posición sigue libre. Consume un
// colonizador y entrega la carga de la flota al nuevo planeta.
func resolveColonization(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	fleetShips, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}

	var expeditionTech int
	if err := tx.QueryRow(ctx, `SELECT expedition_tech FROM users WHERE id = $1`, f.UserID).Scan(&expeditionTech); err != nil {
		return nil, false, err
	}

	var occupied bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM planets
		WHERE galaxy = $1 AND system = $2 AND position = $3 AND planet_type = 1)`,
		f.TargetGalaxy, f.TargetSystem, f.TargetPosition).Scan(&occupied)
	if err != nil {
		return nil, false, err
	}

	var planetCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM planets WHERE user_id = $1 AND planet_type = 1`,
		f.UserID).Scan(&planetCount); err != nil {
		return nil, false, err
	}

	if occupied || planetCount >= colonize.MaxPlanetsFor(expeditionTech) {
		reason := "la posición ya está ocupada"
		if !occupied {
			reason = "has alcanzado el máximo de planetas"
		}
		return &WebSocketMessage{Type: "colonization_failed", Payload: map[string]interface{}{
			"fleet_id": f.ID,
			"reason":   reason,
		}}, false, nil
	}

	tempMax := 60 - 4*f.TargetPosition
	var planetID int64
	err = tx.QueryRow(ctx, `INSERT INTO planets
		(user_id, name, galaxy, system, position, planet_type, diameter, field_max,
		 temp_min, temp_max, metal, crystal, deuterium)
		VALUES ($1, 'Colonia', $2, $3, $4, 1, 12800, 163, $5, $6, $7, $8, $9)
		RETURNING id`,
		f.UserID, f.TargetGalaxy, f.TargetSystem, f.TargetPosition,
		tempMax-40, tempMax, f.Metal, f.Crystal, f.Deuterium).Scan(&planetID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return &WebSocketMessage{Type: "colonization_failed", Payload: map[string]interface{}{
				"fleet_id": f.ID,
				"reason":   "la posición ya está ocupada",
			}}, false, nil
		}
		return nil, false, err
	}

	// El colonizador se consume al fundar la colonia.
	if fleetShips[208] > 1 {
		fleetShips[208]--
	} else {
		delete(fleetShips, 208)
	}
	remainingJSON, err := EncodeCounts(fleetShips)
	if err != nil {
		return nil, false, err
	}

	message := &WebSocketMessage{Type: "colonization_result", Payload: map[string]interface{}{
		"fleet_id":  f.ID,
		"planet_id": planetID,
		"success":   true,
		"galaxy":    f.TargetGalaxy,
		"system":    f.TargetSystem,
		"position":  f.TargetPosition,
	}}

	reportJSON, err := json.Marshal(message.Payload)
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'colonization', $2, $3)`, f.UserID, planetID, string(reportJSON)); err != nil {
		return nil, false, err
	}

	if len(fleetShips) == 0 {
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, metal = 0, crystal = 0,
			deuterium = 0, status = 'done' WHERE id = $2`, remainingJSON, f.ID); err != nil {
			return nil, false, err
		}
		return message, true, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, metal = 0, crystal = 0, deuterium = 0 WHERE id = $2`,
		remainingJSON, f.ID); err != nil {
		return nil, false, err
	}
	f.Ships = remainingJSON
	f.Metal, f.Crystal, f.Deuterium = 0, 0, 0
	return message, false, nil
}

// resolveDeploy mueve naves y carga de forma permanente a otro planeta propio.
// Devuelve si la flota terminó (no vuelve).
func resolveDeploy(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	// La pertenencia/alianza del destino se validó al enviar la flota.
	var targetID int64
	err := tx.QueryRow(ctx, `SELECT id FROM planets WHERE galaxy = $1 AND system = $2
		AND position = $3 AND planet_type = 1`,
		f.TargetGalaxy, f.TargetSystem, f.TargetPosition).Scan(&targetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return &WebSocketMessage{Type: "deployment_failed", Payload: map[string]interface{}{
			"fleet_id": f.ID,
			"reason":   "el planeta destino ya no existe o no es tuyo",
		}}, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	var storedShips string
	if err := tx.QueryRow(ctx, `SELECT ships FROM planets WHERE id = $1 FOR UPDATE`, targetID).Scan(&storedShips); err != nil {
		return nil, false, err
	}
	planetShips, err := ParseCounts(storedShips)
	if err != nil {
		return nil, false, err
	}
	fleetShips, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	AddCounts(planetShips, fleetShips)

	encoded, err := EncodeCounts(planetShips)
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, metal = metal + $2,
		crystal = crystal + $3, deuterium = deuterium + $4 WHERE id = $5`,
		encoded, f.Metal, f.Crystal, f.Deuterium, targetID); err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'done' WHERE id = $1`, f.ID); err != nil {
		return nil, false, err
	}

	return &WebSocketMessage{Type: "deployment_result", Payload: map[string]interface{}{
		"fleet_id":      f.ID,
		"target_planet": targetID,
		"ships":         fleetShips,
	}}, true, nil
}

// resolveRecycle recoge escombros del destino con la capacidad de los recicladores.
func resolveRecycle(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	ships, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	capacity := fleet.Capacity(ships) - (f.Metal + f.Crystal + f.Deuterium)
	if capacity < 0 {
		capacity = 0
	}

	type debrisRow struct {
		ID      int64
		Metal   float64
		Crystal float64
	}

	rows, err := tx.Query(ctx, `SELECT id, debris_metal, debris_crystal FROM planets
		WHERE galaxy = $1 AND system = $2 AND position = $3
		ORDER BY planet_type FOR UPDATE`, f.TargetGalaxy, f.TargetSystem, f.TargetPosition)
	if err != nil {
		return nil, false, err
	}
	debrisRows := make([]debrisRow, 0)
	for rows.Next() {
		var d debrisRow
		if err := rows.Scan(&d.ID, &d.Metal, &d.Crystal); err != nil {
			rows.Close()
			return nil, false, err
		}
		debrisRows = append(debrisRows, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	collectedMetal, collectedCrystal := 0.0, 0.0
	for _, d := range debrisRows {
		if capacity <= 0 {
			break
		}
		takeMetal := math.Min(d.Metal, capacity)
		capacity -= takeMetal
		takeCrystal := math.Min(d.Crystal, capacity)
		capacity -= takeCrystal
		if takeMetal == 0 && takeCrystal == 0 {
			continue
		}
		if _, err := tx.Exec(ctx, `UPDATE planets SET debris_metal = debris_metal - $1,
			debris_crystal = debris_crystal - $2 WHERE id = $3`,
			takeMetal, takeCrystal, d.ID); err != nil {
			return nil, false, err
		}
		collectedMetal += takeMetal
		collectedCrystal += takeCrystal
	}

	if _, err := tx.Exec(ctx, `UPDATE fleets SET metal = metal + $1, crystal = crystal + $2 WHERE id = $3`,
		collectedMetal, collectedCrystal, f.ID); err != nil {
		return nil, false, err
	}
	f.Metal += collectedMetal
	f.Crystal += collectedCrystal

	return &WebSocketMessage{Type: "recycle_result", Payload: map[string]interface{}{
		"fleet_id": f.ID,
		"metal":    collectedMetal,
		"crystal":  collectedCrystal,
	}}, false, nil
}

// expeditionTypeNames nombra los resultados para el cliente y los informes.
var expeditionTypeNames = map[expedition.Type]string{
	expedition.Nothing:    "nothing",
	expedition.Resources:  "resources",
	expedition.DarkMatter: "darkmatter",
	expedition.Ships:      "ships",
	expedition.Combat:     "combat",
	expedition.Lost:       "lost",
	expedition.TimeChange: "time_change",
}

// resolveExpedition resuelve una expedición y aplica el resultado a la flota.
func resolveExpedition(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	fleetShips, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}

	capacity := fleet.Capacity(fleetShips) - (f.Metal + f.Crystal + f.Deuterium)
	if capacity < 0 {
		capacity = 0
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	outcome := expedition.Roll(expedition.Params{
		Ships:     fleetShips,
		Capacity:  capacity,
		TopPoints: 0,
	}, rng)
	return applyExpeditionOutcome(ctx, tx, f, fleetShips, outcome)
}

// applyExpeditionOutcome aplica el resultado de una expedición a la flota.
func applyExpeditionOutcome(ctx context.Context, tx pgx.Tx, f *fleetRow,
	fleetShips map[int]int64, outcome expedition.Outcome) (*WebSocketMessage, bool, error) {
	payload := map[string]interface{}{
		"fleet_id":      f.ID,
		"result":        expeditionTypeNames[outcome.Type],
		"metal":         outcome.Metal,
		"crystal":       outcome.Crystal,
		"deuterium":     outcome.Deuterium,
		"darkmatter":    outcome.DarkMatter,
		"ships":         outcome.Ships,
		"return_factor": outcome.ReturnFactor,
	}
	if outcome.Combat != nil {
		payload["combat_winner"] = outcome.Combat.Winner
		payload["combat_survivors"] = outcome.Combat.AttackerSurvivors
	}
	message := &WebSocketMessage{Type: "expedition_result", Payload: payload}

	reportJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'expedition', $2, $3)`, f.UserID, f.StartPlanetID, string(reportJSON)); err != nil {
		return nil, false, err
	}

	switch outcome.Type {
	case expedition.Resources:
		f.Metal += outcome.Metal
		f.Crystal += outcome.Crystal
		f.Deuterium += outcome.Deuterium
		if _, err := tx.Exec(ctx, `UPDATE fleets SET metal = metal + $1, crystal = crystal + $2,
			deuterium = deuterium + $3 WHERE id = $4`,
			outcome.Metal, outcome.Crystal, outcome.Deuterium, f.ID); err != nil {
			return nil, false, err
		}
	case expedition.DarkMatter:
		if _, err := tx.Exec(ctx, `UPDATE users SET darkmatter = darkmatter + $1 WHERE id = $2`,
			outcome.DarkMatter, f.UserID); err != nil {
			return nil, false, err
		}
	case expedition.Ships:
		AddCounts(fleetShips, outcome.Ships)
		encoded, err := EncodeCounts(fleetShips)
		if err != nil {
			return nil, false, err
		}
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1 WHERE id = $2`, encoded, f.ID); err != nil {
			return nil, false, err
		}
		f.Ships = encoded
	case expedition.Combat:
		encoded, err := EncodeCounts(outcome.Combat.AttackerSurvivors)
		if err != nil {
			return nil, false, err
		}
		if len(outcome.Combat.AttackerSurvivors) == 0 {
			if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1, status = 'done' WHERE id = $2`, encoded, f.ID); err != nil {
				return nil, false, err
			}
			return message, true, nil
		}
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = $1 WHERE id = $2`, encoded, f.ID); err != nil {
			return nil, false, err
		}
		f.Ships = encoded
	case expedition.Lost:
		if _, err := tx.Exec(ctx, `UPDATE fleets SET ships = '{}', status = 'done' WHERE id = $1`, f.ID); err != nil {
			return nil, false, err
		}
		return message, true, nil
	case expedition.TimeChange:
		if outcome.ReturnFactor > 0 {
			duration := f.ArrivalAt.Sub(f.DepartureAt).Seconds()
			adjusted := duration * outcome.ReturnFactor
			if _, err := tx.Exec(ctx, `UPDATE fleets SET return_duration = $1 WHERE id = $2`,
				adjusted, f.ID); err != nil {
				return nil, false, err
			}
		}
	}

	return message, false, nil
}

// resolveMIP resuelve un lanzamiento de misiles interplanetarios (503) con la
// fórmula del original (calculateMIPAttack): los interceptores (502) del
// defensor derriban misiles 1:1 y el ataque restante destruye defensas según
// sus puntos de estructura. Extra: los misiles que impactan saquean recursos.
func resolveMIP(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	ships, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	missiles := ships[503]

	var targetID, targetUserID int64
	var defensesJSON, targetShipsJSON string
	var metal, crystal, deuterium float64
	var targetShieldTech int
	err = tx.QueryRow(ctx, `SELECT p.id, p.user_id, p.defenses, p.ships, p.metal, p.crystal, p.deuterium, u.shield_tech
		FROM planets p JOIN users u ON u.id = p.user_id
		WHERE p.galaxy = $1 AND p.system = $2 AND p.position = $3 AND p.planet_type = 1 FOR UPDATE OF p`,
		f.TargetGalaxy, f.TargetSystem, f.TargetPosition).
		Scan(&targetID, &targetUserID, &defensesJSON, &targetShipsJSON, &metal, &crystal, &deuterium, &targetShieldTech)
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'done' WHERE id = $1`, f.ID); err != nil {
			return nil, false, err
		}
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}

	var attackerMilitaryTech int
	if err := tx.QueryRow(ctx, `SELECT military_tech FROM users WHERE id = $1`, f.UserID).Scan(&attackerMilitaryTech); err != nil {
		return nil, false, err
	}

	defenses, err := ParseCounts(defensesJSON)
	if err != nil {
		return nil, false, err
	}
	targetShips, err := ParseCounts(targetShipsJSON)
	if err != nil {
		return nil, false, err
	}

	// Interceptores del defensor: derriban misiles 1:1.
	interceptors := targetShips[502]
	intercepted := min(interceptors, missiles)
	targetShips[502] -= intercepted
	remaining := missiles - intercepted

	destroyed := make(map[int]int64)
	if remaining > 0 {
		totalAttack := float64(remaining) * 12000 * (1 + 0.1*float64(attackerMilitaryTech))
		// Objetivo primario por defecto: lanzamisiles (401), luego 401..411.
		order := []int{401, 402, 403, 404, 405, 406, 407, 408, 409, 410, 411}
		for _, id := range order {
			count := defenses[id]
			if count <= 0 {
				continue
			}
			spec, ok := fleet.Defenses[id]
			if !ok {
				continue
			}
			structure := (spec.Metal + spec.Crystal) * (1 + 0.1*float64(targetShieldTech)) / 10
			if structure <= 0 {
				continue
			}
			take := min(int64(math.Floor(totalAttack/structure)), count)
			if take > 0 {
				defenses[id] -= take
				destroyed[id] = take
				totalAttack -= float64(take) * structure
			}
			if totalAttack <= 0 {
				break
			}
		}
	}

	targetShipsOut, err := EncodeCounts(targetShips)
	if err != nil {
		return nil, false, err
	}
	defensesOut, err := EncodeCounts(defenses)
	if err != nil {
		return nil, false, err
	}

	// Extra respecto al original: botín de los misiles que impactan.
	var lootMetal, lootCrystal, lootDeuterium float64
	if remaining > 0 {
		cap := 50000 * float64(remaining)
		lootMetal = min(metal, cap)
		lootCrystal = min(crystal, cap)
		lootDeuterium = min(deuterium, cap)
	}

	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, defenses = $2, metal = metal - $3,
		crystal = crystal - $4, deuterium = deuterium - $5 WHERE id = $6`,
		targetShipsOut, defensesOut, lootMetal, lootCrystal, lootDeuterium, targetID); err != nil {
		return nil, false, err
	}
	if lootMetal+lootCrystal+lootDeuterium > 0 {
		if _, err := tx.Exec(ctx, `UPDATE planets SET metal = metal + $1, crystal = crystal + $2,
			deuterium = deuterium + $3 WHERE id = $4`,
			lootMetal, lootCrystal, lootDeuterium, f.StartPlanetID); err != nil {
			return nil, false, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'done' WHERE id = $1`, f.ID); err != nil {
		return nil, false, err
	}

	payload := map[string]interface{}{
		"fleet_id": f.ID, "target_planet_id": targetID,
		"missiles": missiles, "intercepted": intercepted,
		"defenses_destroyed": destroyed,
		"loot":               map[string]float64{"metal": lootMetal, "crystal": lootCrystal, "deuterium": lootDeuterium},
	}
	reportJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'mip', $2, $3)`, f.UserID, targetID, string(reportJSON)); err != nil {
		return nil, false, err
	}
	return &WebSocketMessage{Type: "mip_result", Payload: payload}, true, nil
}

// completeFleetReturn devuelve las naves y la carga al planeta de origen.
func completeFleetReturn(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		FleetID int64 `json:"fleet_id"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return nil, err
	}

	var (
		fleetID       int64
		startPlanetID int64
		ships         string
		metal         float64
		crystal       float64
		deuterium     float64
	)
	err := tx.QueryRow(ctx, `SELECT id, start_planet_id, ships, metal, crystal, deuterium FROM fleets
		WHERE id = $1 AND status = 'returning' FOR UPDATE`, payload.FleetID).
		Scan(&fleetID, &startPlanetID, &ships, &metal, &crystal, &deuterium)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // flota ya procesada o eliminada
	}
	if err != nil {
		return nil, err
	}

	var storedShips string
	if err := tx.QueryRow(ctx, `SELECT ships FROM planets WHERE id = $1 FOR UPDATE`, startPlanetID).Scan(&storedShips); err != nil {
		return nil, err
	}

	planetShips, err := ParseCounts(storedShips)
	if err != nil {
		return nil, err
	}
	fleetShips, err := ParseCounts(ships)
	if err != nil {
		return nil, err
	}
	AddCounts(planetShips, fleetShips)

	encoded, err := EncodeCounts(planetShips)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, metal = metal + $2,
		crystal = crystal + $3, deuterium = deuterium + $4 WHERE id = $5`,
		encoded, metal, crystal, deuterium, startPlanetID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE fleets SET status = 'done' WHERE id = $1`, fleetID); err != nil {
		return nil, err
	}

	return &WebSocketMessage{
		Type: "fleet_returned",
		Payload: map[string]interface{}{
			"fleet_id":  fleetID,
			"planet_id": startPlanetID,
			"ships":     fleetShips,
		},
	}, nil
}
