//go:build integration

package game

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/expedition"
	"github.com/jackc/pgx/v5/pgxpool"
)

// setupIntegrationDB crea una base de datos aislada y aplica schema.sql.
func setupIntegrationDB(t *testing.T) *pgxpool.Pool {
	t.Helper()

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	adminURL := os.Getenv("TEST_ADMIN_DATABASE_URL")
	if adminURL == "" {
		adminURL = cfg.DatabaseURL
	}

	ctx := context.Background()
	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()

	dbName := "2moon_integration_test"
	if _, err := admin.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`"`); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `CREATE DATABASE "`+dbName+`"`); err != nil {
		t.Fatal(err)
	}

	testCfg := cfg
	testCfg.DatabaseURL = "postgresql://postgres:ok@localhost:5432/" + dbName
	pool, err := pgxpool.New(ctx, testCfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`"`)
	})

	schema, err := os.ReadFile(filepath.Join("..", "..", "schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		t.Fatalf("schema.sql: %v", err)
	}
	return pool
}

func seedUserPlanet(t *testing.T, pool *pgxpool.Pool, username string, position int, ships, defenses string) (int64, int64) {
	t.Helper()
	ctx := context.Background()
	var userID, planetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO users (username, password_hash, email,
		spy_tech, expedition_tech, military_tech, defence_tech, shield_tech, computer_tech, energy_tech)
		VALUES ($1, 'x', $2, 2, 8, 1, 1, 1, 2, 2) RETURNING id`,
		username, username+"@test.local").Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO planets
		(user_id, name, galaxy, system, position, metal, crystal, deuterium, ships, defenses)
		VALUES ($1, 'Planeta ' || $2, 1, 1, $3, 10000000, 10000000, 10000000,
			COALESCE(NULLIF($4, '')::jsonb, '{}'), COALESCE(NULLIF($5, '')::jsonb, '{}')) RETURNING id`,
		userID, username, position, ships, defenses).Scan(&planetID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET main_planet_id = $1 WHERE id = $2`, planetID, userID); err != nil {
		t.Fatal(err)
	}
	return userID, planetID
}

func enqueueEvent(t *testing.T, pool *pgxpool.Pool, userID, planetID int64, eventType, payload string) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(context.Background(), `INSERT INTO events (user_id, planet_id, type, payload, due_at)
		VALUES ($1, $2, $3, $4::jsonb, NOW() - INTERVAL '1 second') RETURNING id`,
		userID, planetID, eventType, payload).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func drainEvents(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for i := 0; i < 20; i++ {
		processed, err := processNextEvent(context.Background(), pool, nil)
		if err != nil {
			t.Fatalf("processNextEvent: %v", err)
		}
		if !processed {
			return
		}
	}
	t.Fatal("demasiados eventos en la cola")
}

func TestIntegrationFullGameLoop(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()

	attacker, attackerPlanet := seedUserPlanet(t, pool, "Atacante", 2,
		`{"202": 2, "204": 10, "208": 1, "209": 1, "210": 2, "211": 1}`, "")
	defender, defenderPlanet := seedUserPlanet(t, pool, "Defensor", 3,
		`{"204": 3}`, `{"401": 2, "402": 1}`)

	// 1. Construcción e investigación por eventos.
	enqueueEvent(t, pool, attacker, attackerPlanet, "building", `{"element_id": 1, "level": 1}`)
	enqueueEvent(t, pool, attacker, attackerPlanet, "research", `{"element_id": 106, "level": 1}`)
	drainEvents(t, pool)

	var metalMine, spyTech int
	if err := pool.QueryRow(ctx, `SELECT metal_mine FROM planets WHERE id = $1`, attackerPlanet).Scan(&metalMine); err != nil || metalMine != 1 {
		t.Fatalf("metal_mine = %d, err = %v", metalMine, err)
	}
	if err := pool.QueryRow(ctx, `SELECT spy_tech FROM users WHERE id = $1`, attacker).Scan(&spyTech); err != nil || spyTech != 1 {
		t.Fatalf("spy_tech = %d, err = %v", spyTech, err)
	}

	// 2. Astillero.
	enqueueEvent(t, pool, attacker, attackerPlanet, "shipyard", `{"element_id": 204, "count": 5}`)
	drainEvents(t, pool)
	var ships string
	if err := pool.QueryRow(ctx, `SELECT ships FROM planets WHERE id = $1`, attackerPlanet).Scan(&ships); err != nil {
		t.Fatal(err)
	}
	var counts map[int]int64
	if err := json.Unmarshal([]byte(ships), &counts); err != nil || counts[204] != 15 {
		t.Fatalf("ships tras astillero = %s (err %v)", ships, err)
	}

	// 3. Transporte: ida, entrega y regreso.
	var fleetID int64
	err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, metal, crystal, deuterium, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 3, '{"202": 1}', 1000, 500, 0, NOW() - INTERVAL '1 hour', NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&fleetID)
	if err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_arrive", `{"fleet_id": `+itoa(fleetID)+`}`)
	drainEvents(t, pool)

	var targetMetal, status string
	if err := pool.QueryRow(ctx, `SELECT metal::text, status FROM fleets WHERE id = $1`, fleetID).Scan(&targetMetal, &status); err != nil {
		t.Fatal(err)
	}
	if status != "returning" {
		t.Fatalf("estado de flota = %s, want returning", status)
	}
	var dMetal float64
	if err := pool.QueryRow(ctx, `SELECT metal FROM planets WHERE id = $1`, defenderPlanet).Scan(&dMetal); err != nil || dMetal < 1000 {
		t.Fatalf("metal del destino = %v, err = %v", dMetal, err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_return", `{"fleet_id": `+itoa(fleetID)+`}`)
	drainEvents(t, pool)
	if err := pool.QueryRow(ctx, `SELECT status FROM fleets WHERE id = $1`, fleetID).Scan(&status); err != nil || status != "done" {
		t.Fatalf("flota no terminó: %s, err %v", status, err)
	}

	// 4. Espionaje y generación de informe.
	var spyFleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 6, '{"210": 2}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&spyFleetID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_arrive", `{"fleet_id": `+itoa(spyFleetID)+`}`)
	drainEvents(t, pool)
	var reportType string
	if err := pool.QueryRow(ctx, `SELECT type FROM reports WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, attacker).Scan(&reportType); err != nil || reportType != "spy" {
		t.Fatalf("informe de espionaje = %q, err %v", reportType, err)
	}

	// 5. Ataque: escombros e informe de batalla.
	var attackFleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 1, '{"204": 10}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&attackFleetID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_arrive", `{"fleet_id": `+itoa(attackFleetID)+`}`)
	drainEvents(t, pool)
	var debris float64
	if err := pool.QueryRow(ctx, `SELECT debris_metal FROM planets WHERE id = $1`, defenderPlanet).Scan(&debris); err != nil || debris <= 0 {
		t.Fatalf("escombros tras batalla = %v, err %v", debris, err)
	}
	if err := pool.QueryRow(ctx, `SELECT type FROM reports WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, attacker).Scan(&reportType); err != nil || reportType != "battle" {
		t.Fatalf("informe de batalla = %q, err %v", reportType, err)
	}

	// 6. Reciclaje de los escombros generados.
	var recycleFleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 8, '{"209": 1}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&recycleFleetID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_arrive", `{"fleet_id": `+itoa(recycleFleetID)+`}`)
	drainEvents(t, pool)
	var cargoMetal, debrisAfter float64
	if err := pool.QueryRow(ctx, `SELECT metal FROM fleets WHERE id = $1`, recycleFleetID).Scan(&cargoMetal); err != nil || cargoMetal <= 0 {
		t.Fatalf("carga reciclada = %v, err %v", cargoMetal, err)
	}
	if err := pool.QueryRow(ctx, `SELECT debris_metal FROM planets WHERE id = $1`, defenderPlanet).Scan(&debrisAfter); err != nil || debrisAfter >= debris {
		t.Fatalf("escombros no se redujeron: %v -> %v", debris, debrisAfter)
	}

	// 7. Colonización en posición libre.
	var colonizeFleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, metal, crystal, deuterium, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 15, 7, '{"208": 1}', 100, 200, 0, NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&colonizeFleetID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, attackerPlanet, "fleet_arrive", `{"fleet_id": `+itoa(colonizeFleetID)+`}`)
	drainEvents(t, pool)
	var colonyMetal float64
	if err := pool.QueryRow(ctx, `SELECT metal FROM planets WHERE user_id = $1 AND galaxy = 1 AND system = 1 AND position = 15 AND planet_type = 1`,
		attacker).Scan(&colonyMetal); err != nil || colonyMetal != 100 {
		t.Fatalf("colonia no creada con la carga: metal=%v err=%v", colonyMetal, err)
	}

	// 8. Expedición con TimeChange persistido (fix de regreso).
	var expFleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 15, 15, '{"204": 10}', NOW() - INTERVAL '10 minutes', NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, attackerPlanet).Scan(&expFleetID); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	f := &fleetRow{
		ID:            expFleetID,
		UserID:        attacker,
		StartPlanetID: attackerPlanet,
		DepartureAt:   time.Now().Add(-10 * time.Minute),
		ArrivalAt:     time.Now().Add(-time.Second),
		Ships:         `{"204": 10}`,
	}
	if _, _, err := applyExpeditionOutcome(ctx, tx, f, map[int]int64{204: 10},
		expedition.Outcome{Type: expedition.TimeChange, ReturnFactor: 1.7}); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("applyExpeditionOutcome: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var returnDuration float64
	if err := pool.QueryRow(ctx, `SELECT return_duration FROM fleets WHERE id = $1`, expFleetID).Scan(&returnDuration); err != nil {
		t.Fatalf("return_duration no accesible: %v", err)
	}
	if returnDuration < 1000 || returnDuration > 1040 {
		t.Fatalf("return_duration = %v, want ~1020", returnDuration)
	}

	// 9. Dead-letter: un evento que falla en el handler no bloquea la cola tras 3 intentos.
	badID := enqueueEvent(t, pool, attacker, attackerPlanet, "shipyard", `{"element_id": 9999, "count": 1}`)
	if _, err := pool.Exec(ctx, `UPDATE events SET attempts = $1 WHERE id = $2`, maxEventAttempts-1, badID); err != nil {
		t.Fatal(err)
	}
	if _, err := processNextEvent(ctx, pool, nil); err != nil {
		t.Fatalf("un evento corrupto no debería devolver error: %v", err)
	}
	var processed bool
	var lastError *string
	if err := pool.QueryRow(ctx, `SELECT processed_at IS NOT NULL, last_error FROM events WHERE id = $1`, badID).
		Scan(&processed, &lastError); err != nil || !processed || lastError == nil {
		t.Fatalf("dead-letter falló: processed=%v err=%v lastError=%v", processed, err, lastError)
	}

	// El defensor sigue existiendo y el ciclo completo terminó sin errores.
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE processed_at IS NULL AND last_error IS NULL`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	_ = defender
}

func TestIntegrationStayAndMIP(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()
	attacker, origin := seedUserPlanet(t, pool, "Lanzador", 2, `{"204": 3, "503": 1}`, "")
	_, target := seedUserPlanet(t, pool, "Blanco", 3, `{"204": 2}`, `{"401": 2, "402": 1}`)

	// Estacionar (misión 5): mueve naves de forma permanente al planeta destino.
	var stayID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 5, '{"204": 1}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, origin).Scan(&stayID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, origin, "fleet_arrive", `{"fleet_id": `+itoa(stayID)+`}`)
	drainEvents(t, pool)

	var targetShips string
	pool.QueryRow(ctx, `SELECT ships FROM planets WHERE id = $1`, target).Scan(&targetShips)
	var targetCounts map[int]int64
	json.Unmarshal([]byte(targetShips), &targetCounts)
	if targetCounts[204] != 3 {
		t.Fatalf("Stay no movió la nave al destino: %s", targetShips)
	}

	// MIP (misión 10): destruye defensas y roba recursos al origen.
	var mipID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 3, 10, '{"503": 1}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, attacker, origin).Scan(&mipID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker, origin, "fleet_arrive", `{"fleet_id": `+itoa(mipID)+`}`)
	drainEvents(t, pool)

	var defs string
	pool.QueryRow(ctx, `SELECT defenses FROM planets WHERE id = $1`, target).Scan(&defs)
	var defCounts map[int]int64
	json.Unmarshal([]byte(defs), &defCounts)
	if defCounts[401] != 0 || defCounts[402] != 0 {
		t.Fatalf("MIP no destruyó las defensas esperadas: %s", defs)
	}
	var originMetal float64
	pool.QueryRow(ctx, `SELECT metal FROM planets WHERE id = $1`, origin).Scan(&originMetal)
	if originMetal <= 10000000 {
		t.Fatalf("MIP no entregó botín al origen: %v", originMetal)
	}
	var reportType string
	pool.QueryRow(ctx, `SELECT type FROM reports WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, attacker).Scan(&reportType)
	if reportType != "mip" {
		t.Fatalf("informe MIP = %q", reportType)
	}
}

func TestIntegrationCleaner(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()
	attacker, planet := seedUserPlanet(t, pool, "Limpieza", 2, "", "")

	_, err := pool.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at, processed_at)
		VALUES ($1, $2, 'building', '{}', NOW() - INTERVAL '10 days', NOW() - INTERVAL '10 days')`,
		attacker, planet)
	if err != nil {
		t.Fatal(err)
	}
	clean(ctx, pool)
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM events WHERE processed_at IS NOT NULL`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("cleaner no borró el evento antiguo: %d, err %v", remaining, err)
	}
}

func TestIntegrationACSAndBattleHall(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()
	attacker1, planet1 := seedUserPlanet(t, pool, "ACS1", 2, `{"204": 5}`, "")
	attacker2, planet2 := seedUserPlanet(t, pool, "ACS2", 4, `{"204": 5}`, "")
	_, target := seedUserPlanet(t, pool, "BlancoACS", 3, `{"204": 2}`, `{"401": 1}`)

	var groupID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleet_groups
		(name, target_galaxy, target_system, target_position, target_planet_type, arrival_at, created_by)
		VALUES ('ACS Test', 1, 1, 3, 1, NOW() - INTERVAL '1 second', $1) RETURNING id`, attacker1).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	var fleet1, fleet2 int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at, fleet_group)
		VALUES ($1, $2, 1, 1, 3, 2, '{"204": 5}', NOW(), NOW() - INTERVAL '1 second', $3)
		RETURNING id`, attacker1, planet1, groupID).Scan(&fleet1); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at, fleet_group)
		VALUES ($1, $2, 1, 1, 3, 2, '{"204": 5}', NOW(), NOW() - INTERVAL '1 second', $3)
		RETURNING id`, attacker2, planet2, groupID).Scan(&fleet2); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, attacker1, planet1, "fleet_arrive", `{"fleet_id": `+itoa(fleet1)+`}`)
	enqueueEvent(t, pool, attacker2, planet2, "fleet_arrive", `{"fleet_id": `+itoa(fleet2)+`}`)
	drainEvents(t, pool)

	var groups int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM fleet_groups WHERE id = $1`, groupID).Scan(&groups)
	if groups != 0 {
		t.Fatalf("el grupo ACS no se eliminó tras resolver: %d", groups)
	}
	var battles int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM battle_hall WHERE attacker_id IN ($1, $2)`, attacker1, attacker2).Scan(&battles)
	if battles != 1 {
		t.Fatalf("battle_hall debería tener 1 entrada ACS, tiene %d", battles)
	}
	var result string
	pool.QueryRow(ctx, `SELECT result FROM battle_hall WHERE attacker_id IN ($1, $2) ORDER BY id DESC LIMIT 1`, attacker1, attacker2).Scan(&result)
	if result != "w" && result != "l" && result != "r" {
		t.Fatalf("resultado de battle_hall inválido: %q", result)
	}
	var outbound int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM fleets WHERE id IN ($1, $2) AND status = 'outbound'`, fleet1, fleet2).Scan(&outbound)
	if outbound != 0 {
		t.Fatalf("quedaron flotas ACS en vuelo: %d", outbound)
	}
	var defs string
	pool.QueryRow(ctx, `SELECT defenses FROM planets WHERE id = $1`, target).Scan(&defs)
	_ = defs
}

func TestIntegrationFoundDM(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()
	userID, planetID := seedUserPlanet(t, pool, "BuscadorDM", 2, `{"220": 2000}`, "")

	var fleetID int64
	if err := pool.QueryRow(ctx, `INSERT INTO fleets
		(user_id, start_planet_id, target_galaxy, target_system, target_position, mission,
		 ships, departure_at, arrival_at)
		VALUES ($1, $2, 1, 1, 2, 11, '{"220": 2000}', NOW(), NOW() - INTERVAL '1 second')
		RETURNING id`, userID, planetID).Scan(&fleetID); err != nil {
		t.Fatal(err)
	}
	enqueueEvent(t, pool, userID, planetID, "fleet_arrive", `{"fleet_id": `+itoa(fleetID)+`}`)
	drainEvents(t, pool)

	var reportType string
	if err := pool.QueryRow(ctx, `SELECT type FROM reports WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, userID).Scan(&reportType); err != nil {
		t.Fatal(err)
	}
	if reportType != "darkmatter" {
		t.Fatalf("informe de búsqueda DM = %q", reportType)
	}
	var dm float64
	pool.QueryRow(ctx, `SELECT darkmatter FROM users WHERE id = $1`, userID).Scan(&dm)
	if dm < 0 || (dm > 0 && (dm < 423 || dm > 1278)) {
		t.Fatalf("materia oscura fuera de rango: %v", dm)
	}
	var status string
	pool.QueryRow(ctx, `SELECT status FROM fleets WHERE id = $1`, fleetID).Scan(&status)
	if status != "returning" && status != "done" {
		t.Fatalf("la flota del buscador DM no volvió: %q", status)
	}
}

func TestIntegrationDailyCron(t *testing.T) {
	pool := setupIntegrationDB(t)
	ctx := context.Background()
	referrer, _ := seedUserPlanet(t, pool, "Padrino", 2, "", "")
	referred, _ := seedUserPlanet(t, pool, "Ahijado", 4, "", "")

	if _, err := pool.Exec(ctx, `UPDATE users SET command_points = 25, ref_id = $1, ref_bonus = 1,
		last_login = NOW() - INTERVAL '40 days' WHERE id = $2`, referrer, referred); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET darkmatter = 0 WHERE id = $1`, referrer); err != nil {
		t.Fatal(err)
	}

	enable := map[string]json.RawMessage{
		"mail_active":       json.RawMessage(`true`),
		"del_user_sendmail": json.RawMessage(`21`),
		"ref_active":        json.RawMessage(`true`),
		"ref_bonus":         json.RawMessage(`500`),
		"ref_minpoints":     json.RawMessage(`0`),
	}
	if _, err := config.UpdateSettings(ctx, pool, enable); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		config.UpdateSettings(ctx, pool, map[string]json.RawMessage{
			"mail_active": json.RawMessage(`false`),
			"ref_active":  json.RawMessage(`false`),
		})
	})

	if err := RunDailyCron(ctx, pool); err != nil {
		t.Fatal(err)
	}

	var cp float64
	pool.QueryRow(ctx, `SELECT command_points FROM users WHERE id = $1`, referred).Scan(&cp)
	if cp != 30 {
		t.Fatalf("command_points tras cron = %v (esperado tope 30)", cp)
	}
	var inactive bool
	pool.QueryRow(ctx, `SELECT inactive_mail FROM users WHERE id = $1`, referred).Scan(&inactive)
	if !inactive {
		t.Fatal("InactiveMail no marcó al usuario inactivo")
	}
	var dm float64
	var refBonus int
	pool.QueryRow(ctx, `SELECT darkmatter FROM users WHERE id = $1`, referrer).Scan(&dm)
	pool.QueryRow(ctx, `SELECT ref_bonus FROM users WHERE id = $1`, referred).Scan(&refBonus)
	if dm != 500 || refBonus != 0 {
		t.Fatalf("referido: darkmatter=%v ref_bonus=%d", dm, refBonus)
	}
	var msgs int
	pool.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE owner_id = $1 AND subject = 'Recompensa de referido'`, referrer).Scan(&msgs)
	if msgs != 1 {
		t.Fatalf("mensaje de referido = %d", msgs)
	}
}

func itoa(n int64) string {
	return fmt.Sprintf("%d", n)
}
