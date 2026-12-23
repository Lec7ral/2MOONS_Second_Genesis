//go:build integration

package server_test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/game"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/server"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/ws"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupHTTPDB(t *testing.T) (*pgxpool.Pool, http.Handler) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()

	dbName := "2moon_http_test"
	admin.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`" WITH (FORCE)`)
	if _, err := admin.Exec(ctx, `CREATE DATABASE "`+dbName+`"`); err != nil {
		t.Fatal(err)
	}
	u := strings.Replace(cfg.DatabaseURL, "/2moon_sg", "/"+dbName, 1)
	pool, err := pgxpool.New(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(ctx, `DROP DATABASE IF EXISTS "`+dbName+`" WITH (FORCE)`)
	})

	schema, err := os.ReadFile(filepath.Join("..", "..", "schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		t.Fatalf("schema.sql: %v", err)
	}
	if err := config.LoadSettings(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := auth.EnsureAdminUser(ctx, pool); err != nil {
		t.Fatal(err)
	}
	if err := game.EnsurePveTargets(ctx, pool); err != nil {
		t.Fatal(err)
	}

	auth.JwtKey = []byte(cfg.JWTSecret)
	hub := ws.NewHub()
	go hub.Run()
	return pool, server.NewRouter(cfg, pool, hub)
}

func call(t *testing.T, router http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body == "" {
		reader = bytes.NewReader(nil)
	} else {
		reader = bytes.NewReader([]byte(body))
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func expectOK(t *testing.T, rec *httptest.ResponseRecorder, label string) map[string]any {
	t.Helper()
	if rec.Code != http.StatusOK && rec.Code != http.StatusCreated && rec.Code != http.StatusNoContent {
		t.Fatalf("%s: status %d, body %s", label, rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		return nil
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		// Puede ser un array JSON; no es error.
		return nil
	}
	return out
}

func tokenFor(t *testing.T, router http.Handler, username, password string) string {
	t.Helper()
	rec := call(t, router, "POST", "/api/auth/login", "",
		`{"username":"`+username+`","password":"`+password+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, rec.Code, rec.Body.String())
	}
	var out struct{ Token string }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out.Token
}

func TestHTTPFullSurface(t *testing.T) {
	pool, router := setupHTTPDB(t)
	ctx := context.Background()

	// Registro, login y authz
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Alpha","email":"alpha@test.local","password":"alpha12345"}`), "register Alpha")
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Bravo","email":"bravo@test.local","password":"bravo12345"}`), "register Bravo")
	alpha := tokenFor(t, router, "Alpha", "alpha12345")
	bravo := tokenFor(t, router, "Bravo", "bravo12345")
	admin := tokenFor(t, router, "admin", "admin")
	adminMe := expectOK(t, call(t, router, "GET", "/api/me", admin, ""), "admin /api/me")
	if adminMe["main_planet_id"] == nil || adminMe["auth_level"].(float64) < 2 {
		t.Fatalf("admin debe ser jugador con planeta y permisos extra: %v", adminMe)
	}
	adminPlanetID := int64(adminMe["main_planet_id"].(float64))
	expectOK(t, call(t, router, "GET", "/api/planets/"+itoa(adminPlanetID), admin, ""), "admin planet view")
	adminPlanetJSON := call(t, router, "GET", "/api/planets/"+itoa(adminPlanetID), admin, "").Body.String()
	if !strings.Contains(adminPlanetJSON, `"id":`) || !strings.Contains(adminPlanetJSON, `"galaxy":`) {
		t.Fatalf("GET /api/planets debe usar claves snake_case: %s", adminPlanetJSON[:min(200, len(adminPlanetJSON))])
	}
	expectOK(t, call(t, router, "GET", "/api/admin/config", admin, ""), "admin config as player")

	if rec := call(t, router, "GET", "/api/me", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("/api/me sin token = %d", rec.Code)
	}
	expectOK(t, call(t, router, "GET", "/api/me", alpha, ""), "/api/me")

	var alphaID, alphaPlanet int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE username='Alpha'`).Scan(&alphaID)
	pool.QueryRow(ctx, `SELECT main_planet_id FROM users WHERE id=$1`, alphaID).Scan(&alphaPlanet)
	var bravoID, bravoPlanet int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE username='Bravo'`).Scan(&bravoID)
	pool.QueryRow(ctx, `SELECT main_planet_id FROM users WHERE id=$1`, bravoID).Scan(&bravoPlanet)
	var bravoGalaxy, bravoSystem, bravoPosition int
	pool.QueryRow(ctx, `SELECT galaxy, system, position FROM planets WHERE user_id=$1 AND planet_type=1 LIMIT 1`, bravoID).
		Scan(&bravoGalaxy, &bravoSystem, &bravoPosition)
	pool.Exec(ctx, `UPDATE users SET spy_tech=3, expedition_tech=8, energy_tech=5,
		combustion_tech=5, military_tech=2, defence_tech=2, shield_tech=2, computer_tech=10 WHERE id=$1`, alphaID)
	pool.Exec(ctx, `UPDATE planets SET metal=10000000, crystal=10000000, deuterium=10000000,
		hangar=10, laboratory=5, robot_factory=5, solar_plant=5, missile_silo=4,
		ships='{"202":2,"204":5,"208":1,"209":1,"210":2,"211":1,"503":1}'::jsonb
		WHERE id=$1`, alphaPlanet)
	pool.Exec(ctx, `UPDATE users SET impulse_motor_tech=2 WHERE id=$1`, alphaID)

	pool.Exec(ctx, `INSERT INTO planets (user_id, name, galaxy, system, position, planet_type,
		metal, crystal, deuterium, debris_metal, debris_crystal)
		VALUES ($1,'Destino Fijo',1,149,10,1,1000,1000,1000,5000,2000)`, alphaID)

	// Públicos
	expectOK(t, call(t, router, "GET", "/api/status", "", ""), "/api/status")
	expectOK(t, call(t, router, "GET", "/api/galaxy/1/149", "", ""), "/api/galaxy")

	// Planetas y colas
	expectOK(t, call(t, router, "GET", "/api/planets", alpha, ""), "/api/planets")
	expectOK(t, call(t, router, "GET", "/api/planets/"+itoa(alphaPlanet), alpha, ""), "GET planeta")
	expectOK(t, call(t, router, "PUT", "/api/planets/"+itoa(alphaPlanet), alpha, `{"name":"Nova Prime"}`), "renombrar")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/build", alpha, `{"element_id":1}`), "build")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/research", alpha, `{"element_id":106}`), "research")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/shipyard", alpha, `{"element_id":204,"count":2}`), "shipyard")
	expectOK(t, call(t, router, "GET", "/api/pve/targets", alpha, ""), "pve targets")
	expectOK(t, call(t, router, "GET", "/api/reports", alpha, ""), "reports")

	// Envío de flota y listado
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/fleet/send", alpha,
		`{"target_galaxy":1,"target_system":149,"target_position":10,"mission":3,"ships":{"202":1},"metal":100,"speed":10}`), "fleet/send")
	expectOK(t, call(t, router, "GET", "/api/planets/"+itoa(alphaPlanet)+"/fleets", alpha, ""), "fleets")

	// Mensajes, notas, estadísticas, simulador
	expectOK(t, call(t, router, "POST", "/api/messages", alpha,
		`{"to_username":"Bravo","subject":"Hola","body":"Mensaje de prueba"}`), "messages POST")
	expectOK(t, call(t, router, "GET", "/api/messages", bravo, ""), "messages GET")
	expectOK(t, call(t, router, "POST", "/api/notes", alpha, `{"title":"Nota","body":"Contenido"}`), "notes POST")
	expectOK(t, call(t, router, "GET", "/api/notes", alpha, ""), "notes GET")
	pool.Exec(ctx, `UPDATE users SET darkmatter=5000 WHERE id=$1`, alphaID)
	expectOK(t, call(t, router, "GET", "/api/officiers", alpha, ""), "officiers GET")
	expectOK(t, call(t, router, "POST", "/api/officiers", alpha, `{"element_id":601}`), "officiers hire")
	expectOK(t, call(t, router, "GET", "/api/statistics", alpha, ""), "statistics")
	expectOK(t, call(t, router, "POST", "/api/combat/simulate", alpha,
		`{"attacker_ships":{"204":10},"defender_ships":{"204":5}}`), "combat/simulate")

	var msgID int64
	pool.QueryRow(ctx, `SELECT id FROM messages WHERE owner_id=$1 LIMIT 1`, bravoID).Scan(&msgID)
	expectOK(t, call(t, router, "DELETE", "/api/messages/"+itoa(msgID), bravo, ""), "messages DELETE")

	// Capa social: chat global, amigos, tickets, atajos, búsqueda, ficha
	expectOK(t, call(t, router, "POST", "/api/chat", alpha, `{"text":"Hola galaxia"}`), "chat POST")
	expectOK(t, call(t, router, "GET", "/api/chat", bravo, ""), "chat GET")
	expectOK(t, call(t, router, "POST", "/api/buddies", alpha, `{"user_id":`+itoa(bravoID)+`}`), "buddy request")
	var buddyID int64
	pool.QueryRow(ctx, `SELECT id FROM buddy WHERE sender=$1 AND owner=$2`, alphaID, bravoID).Scan(&buddyID)
	expectOK(t, call(t, router, "GET", "/api/buddies", bravo, ""), "buddies GET")
	expectOK(t, call(t, router, "POST", "/api/buddies/"+itoa(buddyID)+"/accept", bravo, ""), "buddy accept")
	expectOK(t, call(t, router, "DELETE", "/api/buddies/"+itoa(buddyID), alpha, ""), "buddy delete")

	ticket := expectOK(t, call(t, router, "POST", "/api/tickets", alpha,
		`{"category":"general","subject":"Ayuda","message":"Necesito asistencia"}`), "ticket POST")
	ticketID := int64(ticket["id"].(float64))
	expectOK(t, call(t, router, "GET", "/api/tickets", alpha, ""), "tickets GET")
	expectOK(t, call(t, router, "GET", "/api/tickets/"+itoa(ticketID), alpha, ""), "ticket detail")
	expectOK(t, call(t, router, "POST", "/api/tickets/"+itoa(ticketID)+"/answers", admin,
		`{"message":"Te ayudamos"}`), "ticket answer")
	expectOK(t, call(t, router, "POST", "/api/tickets/"+itoa(ticketID)+"/close", alpha, ""), "ticket close")
	expectOK(t, call(t, router, "GET", "/api/records", alpha, ""), "records GET")

	shortcut := expectOK(t, call(t, router, "POST", "/api/shortcuts", alpha,
		`{"name":"Base","galaxy":1,"system":149,"position":10}`), "shortcut POST")
	shortcutID := int64(shortcut["id"].(float64))
	expectOK(t, call(t, router, "GET", "/api/shortcuts", alpha, ""), "shortcuts GET")
	expectOK(t, call(t, router, "DELETE", "/api/shortcuts/"+itoa(shortcutID), alpha, ""), "shortcut DELETE")
	expectOK(t, call(t, router, "GET", "/api/search?q=Alph", alpha, ""), "search")
	expectOK(t, call(t, router, "GET", "/api/players/"+itoa(alphaID), bravo, ""), "player card")
	expectOK(t, call(t, router, "GET", "/api/settings", alpha, ""), "settings GET")
	expectOK(t, call(t, router, "PUT", "/api/settings", alpha,
		`{"lang":"es","theme":"genesis","spy_count":2}`), "settings PUT")

	// Comerciante y vendedor de flota
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/trader", alpha,
		`{"from":"metal","to":"crystal","amount":100}`), "trader")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/dealer", alpha,
		`{"element_id":202,"count":1}`), "fleet dealer")

	// Alianzas completas
	created := expectOK(t, call(t, router, "POST", "/api/alliances", alpha,
		`{"tag":"ALP","name":"Alianza Alpha"}`), "alliances POST")
	allyID := int64(created["alliance_id"].(float64))
	expectOK(t, call(t, router, "GET", "/api/alliances", alpha, ""), "alliances GET")
	expectOK(t, call(t, router, "GET", "/api/alliances/"+itoa(allyID), alpha, ""), "alliances detail")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/join", bravo, ""), "alliances join")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/ranks", alpha,
		`{"name":"Teniente","permissions":10}`), "alliances create rank")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/chat", alpha,
		`{"message":"Bienvenido"}`), "alliances chat POST")
	expectOK(t, call(t, router, "GET", "/api/alliances/"+itoa(allyID)+"/chat", alpha, ""), "alliances chat GET")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/members/"+itoa(bravoID)+"/rank", alpha,
		`{"rank_id":1}`), "alliances assign rank")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/leave", bravo, ""), "alliances leave")

	// Luna: falange, puerta de salto, despliegue y reciclaje
	var moon1, moon2 int64
	pool.QueryRow(ctx, `INSERT INTO planets (user_id, name, is_moon, galaxy, system, position, planet_type,
		diameter, field_max, deuterium, phalanx, jump_gate, ships)
		VALUES ($1,'Luna Uno',TRUE,1,149,10,3,8000,1,10000,3,1,'{"204":2}'::jsonb) RETURNING id`, alphaID).Scan(&moon1)
	pool.QueryRow(ctx, `INSERT INTO planets (user_id, name, is_moon, galaxy, system, position, planet_type,
		diameter, field_max, jump_gate)
		VALUES ($1,'Luna Dos',TRUE,1,149,11,3,8000,1,1) RETURNING id`, alphaID).Scan(&moon2)
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(moon1)+"/phalanx", alpha,
		`{"target_galaxy":1,"target_system":149,"target_position":10}`), "phalanx")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(moon1)+"/jumpgate", alpha,
		`{"target_planet_id":`+itoa(moon2)+`,"ships":{"204":2}}`), "jumpgate")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/fleet/send", alpha,
		`{"target_galaxy":1,"target_system":149,"target_position":10,"mission":8,"ships":{"209":1},"speed":10}`), "fleet recycle")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/fleet/send", alpha,
		`{"target_galaxy":1,"target_system":149,"target_position":10,"mission":5,"ships":{"204":1},"speed":10}`), "fleet stay")
	pool.Exec(ctx, `UPDATE users SET impulse_motor_tech=10 WHERE id=$1`, alphaID)
	var alphaG, alphaS, mipSystem int
	pool.QueryRow(ctx, `SELECT galaxy, system FROM planets WHERE id=$1`, alphaPlanet).Scan(&alphaG, &alphaS)
	for s := alphaS + 1; s <= alphaS+40; s++ {
		var taken bool
		pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM planets WHERE galaxy=$1 AND system=$2 AND position=15)`, alphaG, s).Scan(&taken)
		if !taken {
			mipSystem = s
			break
		}
	}
	if mipSystem == 0 {
		t.Fatal("no se encontró posición libre para MIP")
	}
	pool.Exec(ctx, `INSERT INTO planets (user_id, name, galaxy, system, position, planet_type,
		metal, crystal, deuterium, debris_metal, debris_crystal)
		VALUES ((SELECT id FROM users WHERE username='Renegados'), 'Blanco MIP', $1, $2, 15, 1, 1000, 1000, 1000, 5000, 2000)`,
		alphaG, mipSystem)
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/fleet/send", alpha,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":15,"mission":10,"ships":{"503":1},"speed":10}`, alphaG, mipSystem)), "fleet MIP")

	// Admin: authz, config en vivo, usuarios y baneo
	if rec := call(t, router, "GET", "/api/admin/config", alpha, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("no-admin accedió a /api/admin/config: %d", rec.Code)
	}
	expectOK(t, call(t, router, "GET", "/api/admin/config", admin, ""), "admin GET config")
	updated := expectOK(t, call(t, router, "PUT", "/api/admin/config", admin,
		`{"game_speed":4000}`), "admin PUT config")
	if updated["game_speed"].(float64) != 4000 {
		t.Fatalf("game_speed no se aplicó: %v", updated["game_speed"])
	}
	expectOK(t, call(t, router, "GET", "/api/admin/users", admin, ""), "admin users")
	expectOK(t, call(t, router, "POST", "/api/admin/users/"+itoa(bravoID)+"/ban", admin, `{"banned":true}`), "admin ban")
	if rec := call(t, router, "POST", "/api/auth/login", "",
		`{"username":"Bravo","password":"bravo12345"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("usuario baneado pudo entrar: %d", rec.Code)
	}
	expectOK(t, call(t, router, "POST", "/api/admin/users/"+itoa(bravoID)+"/ban", admin, `{"banned":false}`), "admin unban")
	if rec := call(t, router, "POST", "/api/settings/password", bravo,
		`{"current_password":"wrong","new_password":"bravo12345new"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("cambio de contraseña con actual incorrecta = %d", rec.Code)
	}
	expectOK(t, call(t, router, "POST", "/api/settings/password", bravo,
		`{"current_password":"bravo12345","new_password":"bravo12345new"}`), "password change")
	tokenFor(t, router, "Bravo", "bravo12345new")

	// Registro con referido
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Charlie","email":"charlie@test.local","password":"charlie12345","ref":"Alpha"}`), "register Charlie ref")
	var refID *int64
	var refBonus int
	pool.QueryRow(ctx, `SELECT ref_id, ref_bonus FROM users WHERE username = 'Charlie'`).Scan(&refID, &refBonus)
	if refID == nil || *refID != alphaID || refBonus != 1 {
		t.Fatalf("referido mal registrado: ref_id=%v ref_bonus=%d", refID, refBonus)
	}

	// Extras: era, techtree, battle hall, bans, FAQ, changelog, ACS, foro
	eraInfo := expectOK(t, call(t, router, "GET", "/api/era", "", ""), "era")
	if _, ok := eraInfo["era"]; !ok {
		t.Fatalf("/api/era sin campo era: %v", eraInfo)
	}
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin,
		`{"era_enabled":true,"era_start":"`+time.Now().UTC().Format(time.RFC3339)+`"}`), "enable era")
	var pvePlanetID int64
	pool.QueryRow(ctx, `SELECT planet_id FROM pve_targets ORDER BY difficulty LIMIT 1`).Scan(&pvePlanetID)
	pool.Exec(ctx, `UPDATE pve_targets SET difficulty = 30 WHERE planet_id = $1`, pvePlanetID)
	pveEra1 := call(t, router, "GET", "/api/pve/targets", alpha, "")
	if pveEra1.Code != http.StatusOK || strings.Contains(pveEra1.Body.String(), `"planet_id":`+itoa(pvePlanetID)) {
		t.Fatalf("Ruinas Antiguas no deberían aparecer en Era 1: %s", pveEra1.Body.String())
	}
	if rec := call(t, router, "POST", "/api/planets/"+itoa(alphaPlanet)+"/shipyard", alpha,
		`{"element_id":206,"count":1}`); rec.Code != http.StatusForbidden {
		t.Fatalf("Era 1 debería bloquear cruceros (206): %d %s", rec.Code, rec.Body.String())
	}
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin, `{"era_enabled":false}`), "disable era")
	expectOK(t, call(t, router, "GET", "/api/techtree", alpha, ""), "techtree")
	expectOK(t, call(t, router, "GET", "/api/battlehall", alpha, ""), "battlehall")
	expectOK(t, call(t, router, "GET", "/api/bans", alpha, ""), "bans")
	expectOK(t, call(t, router, "GET", "/api/questions", "", ""), "questions")
	expectOK(t, call(t, router, "GET", "/api/changelog", "", ""), "changelog")
	acsGroup := expectOK(t, call(t, router, "POST", "/api/acs", alpha,
		`{"name":"Grupo Test","target_galaxy":1,"target_system":1,"target_position":3}`), "acs create")
	if acsGroup == nil || acsGroup["id"] == nil {
		t.Fatalf("respuesta ACS inválida: %v", acsGroup)
	}
	expectOK(t, call(t, router, "GET", "/api/acs", alpha, ""), "acs list")
	if rec := call(t, router, "GET", "/board", "", ""); rec.Code != http.StatusFound || rec.Header().Get("Location") == "" {
		t.Fatalf("/board = %d location=%q", rec.Code, rec.Header().Get("Location"))
	}
	status := expectOK(t, call(t, router, "GET", "/api/status", "", ""), "status")
	for _, key := range []string{"forum_url", "darkmatter_cost_trader", "trade_allowed_ships", "trade_charge"} {
		if _, ok := status[key]; !ok {
			t.Fatalf("/api/status sin %s", key)
		}
	}

	// GDD: talentos, Cuenta Commander, cosméticos y Sector Cero
	pool.Exec(ctx, `UPDATE planets SET metal_mine=50, crystal_mine=50, deuterium_synthesizer=50 WHERE id=$1`, alphaPlanet)
	talentState := expectOK(t, call(t, router, "GET", "/api/talents", alpha, ""), "talents GET")
	if talentState["unlocked"] != true {
		t.Fatalf("talentos deberían estar desbloqueados: %v", talentState)
	}
	expectOK(t, call(t, router, "POST", "/api/talents/faction", alpha, `{"faction":"minero"}`), "talent faction")
	if rec := call(t, router, "POST", "/api/talents/faction", alpha, `{"faction":"mando"}`); rec.Code != http.StatusConflict {
		t.Fatalf("segunda facción debería fallar: %d", rec.Code)
	}
	expectOK(t, call(t, router, "POST", "/api/talents/activate", alpha, ""), "talent activate")
	if rec := call(t, router, "POST", "/api/talents/activate", alpha, ""); rec.Code != http.StatusConflict {
		t.Fatalf("activar en recarga debería fallar: %d", rec.Code)
	}
	expectOK(t, call(t, router, "GET", "/api/talents", alpha, ""), "talents GET after")

	pool.Exec(ctx, `UPDATE users SET darkmatter=30000 WHERE id=$1`, alphaID)
	cmd := expectOK(t, call(t, router, "POST", "/api/commander", alpha, ""), "commander POST")
	if cmd["active"] != true || cmd["queue_slots"].(float64) != 10 {
		t.Fatalf("Commander no aplicó ventajas: %v", cmd)
	}
	expectOK(t, call(t, router, "GET", "/api/commander", alpha, ""), "commander GET")
	expectOK(t, call(t, router, "GET", "/api/cosmetics", alpha, ""), "cosmetics GET")
	skin := expectOK(t, call(t, router, "POST", "/api/cosmetics", alpha, `{"skin":"lava"}`), "cosmetics POST")
	if skin["active"] != "lava" {
		t.Fatalf("cosmético no aplicado: %v", skin)
	}

	// Sector Cero: donación de alianza -> asedio -> ataque de otra alianza
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin,
		`{"sector_zero_target":1000000,"sector_zero_siege_days":5}`), "sector zero config")
	pool.Exec(ctx, `UPDATE planets SET metal=10000000, crystal=10000000, deuterium=10000000 WHERE id=$1`, alphaPlanet)
	zero := expectOK(t, call(t, router, "GET", "/api/sector-zero", alpha, ""), "sector zero GET")
	if zero["unlocked"] != true {
		t.Fatalf("Sector Cero debería estar desbloqueado sin eras: %v", zero)
	}
	siege := expectOK(t, call(t, router, "POST", "/api/sector-zero/donate", alpha,
		`{"metal":400000,"crystal":400000,"deuterium":400000}`), "sector zero donate")
	if siege["status"] != "siege" {
		t.Fatalf("donación no inició asedio: %v", siege)
	}
	pool.Exec(ctx, `UPDATE planets SET ships='{}'::jsonb, defenses='{}'::jsonb WHERE user_id=$1`, alphaID)
	pool.Exec(ctx, `UPDATE planets SET ships='{}'::jsonb, defenses='{}'::jsonb WHERE id=$1`, bravoPlanet)
	bravoAlly := expectOK(t, call(t, router, "POST", "/api/alliances", bravo, `{"tag":"BRV","name":"Alianza Bravo"}`), "bravo alliance")
	bravoAllyID := int64(bravoAlly["alliance_id"].(float64))
	repelled := expectOK(t, call(t, router, "POST", "/api/sector-zero/attack", bravo, ""), "sector zero attack repelled")
	if repelled["destroyed"] != false {
		t.Fatalf("ataque débil no debería destruir la antena: %v", repelled)
	}
	pool.Exec(ctx, `UPDATE planets SET ships='{"214":50}'::jsonb WHERE id=$1`, bravoPlanet)
	destroyed := expectOK(t, call(t, router, "POST", "/api/sector-zero/attack", bravo, ""), "sector zero attack")
	if destroyed["destroyed"] != true {
		t.Fatalf("ataque fuerte debería destruir la antena: %v", destroyed)
	}
	zero = expectOK(t, call(t, router, "GET", "/api/sector-zero", alpha, ""), "sector zero after")
	if zero["status"] != "building" || zero["resources"].(float64) != 0 {
		t.Fatalf("Sector Cero no se reinició tras destrucción: %v", zero)
	}
	// Victoria de temporada: asedio completado -> medalla persistente.
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin, `{"sector_zero_target":3000}`), "sector zero target")
	expectOK(t, call(t, router, "POST", "/api/sector-zero/donate", alpha,
		`{"metal":1000,"crystal":1000,"deuterium":1000}`), "sector zero donate victory")
	pool.Exec(ctx, `UPDATE sector_zero SET siege_ends_at = NOW() - INTERVAL '1 hour'`)
	victory := expectOK(t, call(t, router, "GET", "/api/sector-zero", alpha, ""), "sector zero victory")
	if victory["status"] != "victory" || victory["winner_alliance_id"] == nil {
		t.Fatalf("Sector Cero no entregó la victoria: %v", victory)
	}
	var medals string
	pool.QueryRow(ctx, `SELECT medals FROM users WHERE id=$1`, alphaID).Scan(&medals)
	if !strings.Contains(medals, "Vencedor del Sector Cero") {
		t.Fatalf("medalla de victoria no entregada: %s", medals)
	}
	// Diplomacia de alianzas: pacto de no agresión bloquea ataques PVP.
	pact := expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/diplomacy", alpha,
		fmt.Sprintf(`{"target_alliance_id":%d,"level":4,"text":"No nos ataquemos"}`, bravoAllyID)), "diplomacy create")
	pactID := int64(pact["id"].(float64))
	if pact["accept"] != false {
		t.Fatalf("pacto 4 debería quedar pendiente: %v", pact)
	}
	dipList := expectOK(t, call(t, router, "GET", "/api/alliances/"+itoa(allyID)+"/diplomacy", alpha, ""), "diplomacy list")
	if _, ok := dipList["levels"]; !ok {
		t.Fatalf("/diplomacy sin catálogo de niveles: %v", dipList)
	}
	expectOK(t, call(t, router, "POST", "/api/alliances/diplomacy/"+itoa(pactID)+"/accept", bravo, ""), "diplomacy accept")
	var alphaGalaxyForDip, alphaSystemForDip, alphaPositionForDip int
	pool.QueryRow(ctx, `SELECT galaxy, system, position FROM planets WHERE id=$1`, alphaPlanet).
		Scan(&alphaGalaxyForDip, &alphaSystemForDip, &alphaPositionForDip)
	pool.Exec(ctx, `UPDATE planets SET deuterium=10000000 WHERE id=$1`, bravoPlanet)
	if rec := call(t, router, "POST", "/api/planets/"+itoa(bravoPlanet)+"/fleet/send", bravo,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":%d,"mission":1,"ships":{"214":1},"speed":10}`,
			alphaGalaxyForDip, alphaSystemForDip, alphaPositionForDip)); rec.Code != http.StatusForbidden {
		t.Fatalf("pacto de no agresión no bloqueó ataque: %d %s", rec.Code, rec.Body.String())
	}
	expectOK(t, call(t, router, "DELETE", "/api/alliances/diplomacy/"+itoa(pactID), alpha, ""), "diplomacy delete")
	war := expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/diplomacy", alpha,
		fmt.Sprintf(`{"target_alliance_id":%d,"level":5,"text":"Guerra"}`, bravoAllyID)), "diplomacy war")
	if war["accept"] != true {
		t.Fatalf("guerra debería activarse al instante: %v", war)
	}
	expectOK(t, call(t, router, "POST", "/api/alliances/diplomacy/"+itoa(int64(war["id"].(float64)))+"/reject", bravo, ""), "diplomacy reject")

	// Chat del original: baneos, invitaciones y usuarios conectados
	ban := expectOK(t, call(t, router, "POST", "/api/chat/bans", admin,
		`{"user_id":`+itoa(alphaID)+`}`), "chat ban")
	if ban["user_id"].(float64) != float64(alphaID) {
		t.Fatalf("baneo incorrecto: %v", ban)
	}
	if rec := call(t, router, "POST", "/api/chat", alpha, `{"text":"Bloqueado"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("usuario baneado pudo escribir en el chat: %d", rec.Code)
	}
	expectOK(t, call(t, router, "GET", "/api/chat/bans", admin, ""), "chat bans list")
	expectOK(t, call(t, router, "DELETE", "/api/chat/bans/"+itoa(alphaID), admin, ""), "chat unban")
	expectOK(t, call(t, router, "POST", "/api/chat", alpha, `{"text":"De nuevo en el chat"}`), "chat post after unban")
	expectOK(t, call(t, router, "POST", "/api/chat/invitations", admin,
		`{"user_id":`+itoa(alphaID)+`,"channel":2}`), "chat invite")
	invites := call(t, router, "GET", "/api/chat/invitations", alpha, "")
	if invites.Code != http.StatusOK || !strings.Contains(invites.Body.String(), `"channel":2`) {
		t.Fatalf("invitación no visible para el usuario: %d %s", invites.Code, invites.Body.String())
	}
	expectOK(t, call(t, router, "GET", "/api/chat/invitations?all=1", admin, ""), "chat invitations staff")
	expectOK(t, call(t, router, "POST", "/api/chat", alpha, `{"channel":2,"text":"Canal privado"}`), "chat private post")
	if rec := call(t, router, "POST", "/api/chat", bravo, `{"channel":2,"text":"Sin invitación"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("usuario sin invitación pudo escribir en canal 2: %d", rec.Code)
	}
	online := call(t, router, "GET", "/api/chat/online?channel=2", alpha, "")
	if online.Code != http.StatusOK || !strings.Contains(online.Body.String(), `"user_id":`+itoa(alphaID)) {
		t.Fatalf("chat_online no registró al usuario: %d %s", online.Code, online.Body.String())
	}
	expectOK(t, call(t, router, "DELETE", "/api/chat/invitations/2", alpha, ""), "chat invite delete")

	// Solicitudes de ingreso a alianza (alliance_request)
	settings := expectOK(t, call(t, router, "PUT", "/api/alliances/"+itoa(allyID)+"/settings", alpha,
		`{"ally_request":"Motivación","ally_max_members":10}`), "alliance settings")
	if settings["ally_request"] != "Motivación" {
		t.Fatalf("ajustes no aplicados: %v", settings)
	}
	charlie := tokenFor(t, router, "Charlie", "charlie12345")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/apply", charlie,
		`{"text":"Quiero unirme"}`), "alliance apply")
	requests := call(t, router, "GET", "/api/alliances/"+itoa(allyID)+"/requests", alpha, "")
	if requests.Code != http.StatusOK || !strings.Contains(requests.Body.String(), "Quiero unirme") {
		t.Fatalf("solicitud no listada: %d %s", requests.Code, requests.Body.String())
	}
	var charlieID int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE username='Charlie'`).Scan(&charlieID)
	var requestID int64
	pool.QueryRow(ctx, `SELECT id FROM alliance_request WHERE alliance_id=$1 AND user_id=$2`, allyID, charlieID).
		Scan(&requestID)
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/requests/"+itoa(requestID)+"/accept", alpha, ""),
		"alliance request accept")
	charlieMe := expectOK(t, call(t, router, "GET", "/api/me", charlie, ""), "charlie me after accept")
	if charlieMe["alliance_id"].(float64) != float64(allyID) {
		t.Fatalf("Charlie no fue admitido en la alianza: %v", charlieMe)
	}
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Delta","email":"delta@test.local","password":"delta12345"}`), "register Delta")
	delta := tokenFor(t, router, "Delta", "delta12345")
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/apply", delta,
		`{"text":"Solicitud de Delta"}`), "alliance apply Delta")
	var deltaID int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE username='Delta'`).Scan(&deltaID)
	pool.QueryRow(ctx, `SELECT id FROM alliance_request WHERE alliance_id=$1 AND user_id=$2`, allyID, deltaID).
		Scan(&requestID)
	expectOK(t, call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/requests/"+itoa(requestID)+"/reject", alpha, ""),
		"alliance request reject")
	expectOK(t, call(t, router, "PUT", "/api/alliances/"+itoa(allyID)+"/settings", alpha,
		`{"ally_request_notallow":true}`), "alliance settings notallow")
	if rec := call(t, router, "POST", "/api/alliances/"+itoa(allyID)+"/apply", delta, `{"text":"Otra"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("solicitud permitida con ally_request_notallow: %d", rec.Code)
	}

	// Web Push VAPID: alta, prueba y disparo automático en ataque entrante
	var pushCount atomic.Int64
	var lastVAPID, lastEncoding string
	var lastBody []byte
	pushSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pushCount.Add(1)
		lastVAPID = r.Header.Get("Authorization")
		lastEncoding = r.Header.Get("Content-Encoding")
		lastBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusCreated)
	}))
	defer pushSrv.Close()
	uaKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	uaPub := base64.RawURLEncoding.EncodeToString(elliptic.Marshal(elliptic.P256(), uaKey.X, uaKey.Y))
	uaAuth := make([]byte, 16)
	rand.Read(uaAuth)
	vapid := expectOK(t, call(t, router, "GET", "/api/push/vapid", "", ""), "vapid public key")
	if vapid["enabled"] != true || len(vapid["public_key"].(string)) < 80 {
		t.Fatalf("VAPID no disponible: %v", vapid)
	}
	expectOK(t, call(t, router, "POST", "/api/push/subscriptions", alpha,
		fmt.Sprintf(`{"endpoint":%q,"keys":{"p256dh":%q,"auth":%q}}`, pushSrv.URL, uaPub,
			base64.RawURLEncoding.EncodeToString(uaAuth))), "push subscribe")
	subsList := call(t, router, "GET", "/api/push/subscriptions", alpha, "")
	if subsList.Code != http.StatusOK || !strings.Contains(subsList.Body.String(), pushSrv.URL) {
		t.Fatalf("suscripción no listada: %d %s", subsList.Code, subsList.Body.String())
	}
	expectOK(t, call(t, router, "POST", "/api/push/test", alpha, ""), "push test")
	if pushCount.Load() != 1 || !strings.HasPrefix(lastVAPID, "vapid t=") ||
		!strings.Contains(lastVAPID, "k=") || lastEncoding != "aes128gcm" || len(lastBody) < 100 {
		t.Fatalf("push VAPID malformado: count=%d auth=%q enc=%q len=%d",
			pushCount.Load(), lastVAPID, lastEncoding, len(lastBody))
	}

	// WebSocket: sin token -> 401; con token -> upgrade real y alerta de ataque entrante
	if rec := call(t, router, "GET", "/ws", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("/ws sin token = %d", rec.Code)
	}
	claims := &auth.Claims{UserID: alphaID, RegisteredClaims: jwt.RegisteredClaims{}}
	validToken, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(auth.JwtKey)
	wsServer := httptest.NewServer(router)
	defer wsServer.Close()
	wsConn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(wsServer.URL, "http")+"/ws?token="+validToken, nil)
	if err != nil {
		t.Fatalf("/ws con token válido falló: %v (status %v)", err, resp.StatusCode)
	}
	var alphaGalaxy, alphaSystem, alphaPosition int
	pool.QueryRow(ctx, `SELECT galaxy, system, position FROM planets WHERE id=$1`, alphaPlanet).
		Scan(&alphaGalaxy, &alphaSystem, &alphaPosition)
	pool.Exec(ctx, `UPDATE planets SET deuterium=10000000 WHERE id=$1`, bravoPlanet)
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(bravoPlanet)+"/fleet/send", bravo,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":%d,"mission":1,"ships":{"214":1},"speed":10}`,
			alphaGalaxy, alphaSystem, alphaPosition)), "fleet attack for alert")
	wsConn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		_, data, err := wsConn.ReadMessage()
		if err != nil {
			t.Fatalf("no se recibió alerta incoming_attack: %v", err)
		}
		if strings.Contains(string(data), "incoming_attack") {
			break
		}
	}
	wsConn.Close()
	// El ataque entrante debe disparar también Web Push VAPID al defensor.
	deadline := time.Now().Add(4 * time.Second)
	for pushCount.Load() < 2 && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if pushCount.Load() < 2 {
		t.Fatalf("ataque entrante no disparó push VAPID (count=%d)", pushCount.Load())
	}
	expectOK(t, call(t, router, "DELETE", "/api/push/subscriptions", alpha,
		`{"endpoint":`+fmt.Sprintf("%q", pushSrv.URL)+`}`), "push unsubscribe")
	after := call(t, router, "GET", "/api/push/subscriptions", alpha, "")
	if strings.Contains(after.Body.String(), pushSrv.URL) {
		t.Fatalf("suscripción no eliminada: %s", after.Body.String())
	}
}

func TestOriginalRules(t *testing.T) {
	pool, router := setupHTTPDB(t)
	ctx := context.Background()
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Rules","email":"rules@test.local","password":"rules12345"}`), "register")
	pilot := tokenFor(t, router, "Rules", "rules12345")
	admin := tokenFor(t, router, "admin", "admin")
	var uid, pid int64
	pool.QueryRow(ctx, `SELECT id, main_planet_id FROM users WHERE username='Rules'`).Scan(&uid, &pid)
	pool.Exec(ctx, `UPDATE planets SET metal=10000000, crystal=10000000, deuterium=10000000,
		robot_factory=0, hangar=5, laboratory=0, field_max=5, terraformer=0, moon_base=0 WHERE id=$1`, pid)
	pool.Exec(ctx, `UPDATE users SET combustion_tech=5, computer_tech=0, impulse_motor_tech=1, expedition_tech=1 WHERE id=$1`, uid)

	// CalculateMaxPlanetFields: field_max=5 con hangar=5 permite solo 1 edificio nuevo.
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(pid)+"/build", pilot, `{"element_id":1}`), "build 1")
	if rec := call(t, router, "POST", "/api/planets/"+itoa(pid)+"/build", pilot, `{"element_id":2}`); rec.Code != http.StatusConflict {
		t.Fatalf("tope de campos no aplicado: %d %s", rec.Code, rec.Body.String())
	}
	pool.Exec(ctx, `UPDATE planets SET building_queue=NULL, field_max=163, terraformer=2 WHERE id=$1`, pid)

	// isModuleAvailable: desactivar módulo Edificios (índice 2) bloquea a jugadores, no a admin.
	mods := strings.Repeat("1", 43)
	mods = mods[:2] + "0" + mods[3:]
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin, `{"moduls":"`+mods+`"}`), "disable module 2")
	if rec := call(t, router, "POST", "/api/planets/"+itoa(pid)+"/build", pilot, `{"element_id":1}`); rec.Code != http.StatusForbidden {
		t.Fatalf("módulo desactivado no bloqueó a jugador: %d", rec.Code)
	}
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin, `{"moduls":"`+strings.Repeat("1", 43)+`"}`), "restore modules")

	// getMaxConstructibleRockets: 502 + 2*503 <= silo*10*max(1,silo_factor).
	pool.Exec(ctx, `UPDATE planets SET missile_silo=4 WHERE id=$1`, pid)
	pool.Exec(ctx, `UPDATE users SET impulse_motor_tech=4 WHERE id=$1`, uid)
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(pid)+"/shipyard", pilot,
		`{"element_id":502,"count":10}`), "build 10 interceptors")
	if rec := call(t, router, "POST", "/api/planets/"+itoa(pid)+"/shipyard", pilot,
		`{"element_id":503,"count":16}`); rec.Code != http.StatusConflict {
		t.Fatalf("límite combinado de misiles no aplicado: %d %s", rec.Code, rec.Body.String())
	}

	// GetMaxFleetSlots: 1 + computer_tech(0) = 1 flota simultánea.
	pool.Exec(ctx, `UPDATE planets SET ships=jsonb_build_object('202', 10) WHERE id=$1`, pid)
	var g, s int
	pool.QueryRow(ctx, `SELECT galaxy, system FROM planets WHERE id=$1`, pid).Scan(&g, &s)
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(pid)+"/fleet/send", pilot,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":12,"mission":15,"ships":{"202":1},"speed":10}`, g, s)), "fleet 1")
	if rec := call(t, router, "POST", "/api/planets/"+itoa(pid)+"/fleet/send", pilot,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":12,"mission":15,"ships":{"202":1},"speed":10}`, g, s)); rec.Code != http.StatusConflict {
		t.Fatalf("GetMaxFleetSlots no aplicado: %d %s", rec.Code, rec.Body.String())
	}

	// inMissileRange: impulse_motor_tech=1 -> alcance 4 sistemas, misma galaxia.
	pool.Exec(ctx, `UPDATE users SET computer_tech=2, impulse_motor_tech=1 WHERE id=$1`, uid)
	pool.Exec(ctx, `UPDATE planets SET ships=ships || '{"503": 1}'::jsonb WHERE id=$1`, pid)
	pool.Exec(ctx, `INSERT INTO planets (user_id, name, galaxy, system, position, planet_type)
		VALUES ((SELECT id FROM users WHERE username='Renegados'), 'Fuera de alcance', $1, $2, 12, 1)`, g, s+10)
	if rec := call(t, router, "POST", "/api/planets/"+itoa(pid)+"/fleet/send", pilot,
		fmt.Sprintf(`{"target_galaxy":%d,"target_system":%d,"target_position":12,"mission":10,"ships":{"503":1},"speed":10}`, g, s+10)); rec.Code != http.StatusForbidden {
		t.Fatalf("alcance MIP no aplicado: %d %s", rec.Code, rec.Body.String())
	}
}
func TestConfigKnobsLive(t *testing.T) {
	pool, router := setupHTTPDB(t)
	ctx := context.Background()
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Pilot","email":"pilot@test.local","password":"pilot12345"}`), "register")
	pilot := tokenFor(t, router, "Pilot", "pilot12345")
	admin := tokenFor(t, router, "admin", "admin")
	var planetID int64
	pool.QueryRow(ctx, `SELECT main_planet_id FROM users WHERE username='Pilot'`).Scan(&planetID)

	// Límite configurable de cola de edificios y energía base.
	updated := expectOK(t, call(t, router, "PUT", "/api/admin/config", admin,
		`{"max_elements_build":2,"energy_basic_income":50,"chat_closed":true}`), "config update")
	if updated["max_elements_build"].(float64) != 2 || updated["energy_basic_income"].(float64) != 50 {
		t.Fatalf("config no aplicada: %v", updated)
	}
	st := expectOK(t, call(t, router, "GET", "/api/status", "", ""), "status")
	if st["max_elements_build"].(float64) != 2 || st["game_disable"].(bool) != false {
		t.Fatalf("status no refleja configuración: %v", st)
	}
	if rec := call(t, router, "POST", "/api/chat", pilot, `{"text":"hola"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("chat_closed no bloqueó mensaje: %d", rec.Code)
	}
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(planetID)+"/build", pilot,
		`{"element_id":1}`), "build 1")
	expectOK(t, call(t, router, "POST", "/api/planets/"+itoa(planetID)+"/build", pilot,
		`{"element_id":2}`), "build 2")
	if rec := call(t, router, "POST", "/api/planets/"+itoa(planetID)+"/build", pilot,
		`{"element_id":4}`); rec.Code != http.StatusConflict {
		t.Fatalf("max_elements_build=2 no bloqueó tercera construcción: %d %s", rec.Code, rec.Body.String())
	}

	// Cierre del servidor: bloquea jugadores, no administradores.
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin,
		`{"game_disable":true,"close_reason":"Mantenimiento"}`), "disable server")
	if rec := call(t, router, "POST", "/api/auth/login", "",
		`{"username":"Pilot","password":"pilot12345"}`); rec.Code != http.StatusForbidden {
		t.Fatalf("game_disable no bloqueó login de jugador: %d", rec.Code)
	}
	expectOK(t, call(t, router, "POST", "/api/auth/login", "", `{"username":"admin","password":"admin"}`),
		"admin login mientras servidor cerrado")
	expectOK(t, call(t, router, "PUT", "/api/admin/config", admin, `{"game_disable":false,"chat_closed":false}`),
		"restore server")
}

func TestLostPassword(t *testing.T) {
	pool, router := setupHTTPDB(t)
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"Recover","email":"recover@test.local","password":"oldpass12345"}`), "register")
	res := expectOK(t, call(t, router, "POST", "/api/auth/lostpassword", "",
		`{"email":"recover@test.local"}`), "lostpassword")
	token, _ := res["dev_token"].(string)
	if len(token) != 64 {
		t.Fatalf("token de recuperación ausente en desarrollo: %v", res)
	}
	expectOK(t, call(t, router, "POST", "/api/auth/resetpassword", "",
		`{"token":"`+token+`","password":"newpass12345"}`), "resetpassword")
	expectOK(t, call(t, router, "POST", "/api/auth/login", "",
		`{"username":"Recover","password":"newpass12345"}`), "login with new password")
	unknown := expectOK(t, call(t, router, "POST", "/api/auth/lostpassword", "",
		`{"email":"nobody@test.local"}`), "lostpassword unknown")
	if tok, _ := unknown["dev_token"].(string); tok != "" {
		t.Fatal("no debe filtrar token para email inexistente")
	}
	_ = pool
}

func TestAdminTools(t *testing.T) {
	pool, router := setupHTTPDB(t)
	ctx := context.Background()
	expectOK(t, call(t, router, "POST", "/api/auth/register", "",
		`{"username":"ToolUser","email":"tool@test.local","password":"tool12345","lang":"de"}`), "register")
	pilot := tokenFor(t, router, "ToolUser", "tool12345")
	admin := tokenFor(t, router, "admin", "admin")
	var uid, pid int64
	pool.QueryRow(ctx, `SELECT id, main_planet_id FROM users WHERE username='ToolUser'`).Scan(&uid, &pid)
	gave := expectOK(t, call(t, router, "POST", "/api/admin/giveaway", admin,
		`{"user_ids":[`+itoa(uid)+`],"metal":5000,"darkmatter":100}`), "giveaway")
	if gave["delivered_to"].(float64) != 1 {
		t.Fatalf("giveaway falló: %v", gave)
	}
	var metal float64
	pool.QueryRow(ctx, `SELECT metal FROM planets WHERE id=$1`, pid).Scan(&metal)
	if metal < 5000 {
		t.Fatalf("recursos no entregados: %f", metal)
	}
	msg := expectOK(t, call(t, router, "POST", "/api/admin/massmessage", admin,
		`{"subject":"Aviso","body":"[b]Mantenimiento[/b]"}`), "massmessage")
	if msg["sent"].(float64) < 1 {
		t.Fatalf("mensaje masivo no enviado: %v", msg)
	}
	expectOK(t, call(t, router, "GET", "/api/admin/fleets", admin, ""), "admin fleets")
	expectOK(t, call(t, router, "GET", "/api/admin/logs", admin, ""), "admin logs")
	expectOK(t, call(t, router, "POST", "/api/admin/cron", admin, `{"name":"clean"}`), "admin cron clean")
	expectOK(t, call(t, router, "GET", "/api/me", pilot, ""), "pilot me")
}

func TestMultiUniverse(t *testing.T) {
	_, router := setupHTTPDB(t)
	t.Cleanup(func() {
		cfg, _ := config.Load()
		admin, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
		if err == nil {
			var cur string
			admin.QueryRow(context.Background(), `SELECT current_database()`).Scan(&cur)
			admin.Exec(context.Background(), `DROP DATABASE IF EXISTS "`+cur+`_u2" WITH (FORCE)`)
			admin.Close()
		}
	})
	admin := tokenFor(t, router, "admin", "admin")
	created := expectOK(t, call(t, router, "POST", "/api/admin/universes", admin,
		`{"id":2,"name":"Universo Test"}`), "create universe 2")
	if created["prefix"] != "/u/2" {
		t.Fatalf("prefijo inesperado: %v", created)
	}
	expectOK(t, call(t, router, "GET", "/u/2/api/status", "", ""), "universe 2 status")
	expectOK(t, call(t, router, "POST", "/u/2/api/auth/register", "",
		`{"username":"U2Player","email":"u2@test.local","password":"u2pass12345"}`), "register in universe 2")
	u2 := tokenForPrefix(t, router, "/u/2", "U2Player", "u2pass12345")
	expectOK(t, call(t, router, "GET", "/u/2/api/me", u2, ""), "universe 2 me")
	if rec := call(t, router, "GET", "/api/me", u2, ""); rec.Code == http.StatusOK {
		t.Fatal("el token del universo 2 no debe ser válido en el universo 1")
	}
}

func tokenForPrefix(t *testing.T, router http.Handler, prefix, user, pass string) string {
	t.Helper()
	rec := call(t, router, "POST", prefix+"/api/auth/login", "",
		`{"username":"`+user+`","password":"`+pass+`"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s%s: %d %s", prefix, user, rec.Code, rec.Body.String())
	}
	var out struct{ Token string }
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.Token == "" {
		t.Fatalf("token inválido: %s", rec.Body.String())
	}
	return out.Token
}

func itoa(n int64) string {
	return fmt.Sprintf("%d", n)
}
