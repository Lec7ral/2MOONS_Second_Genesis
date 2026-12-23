package game

import (
	"context"
	"encoding/json"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func kindName(k construction.Kind) string {
	switch k {
	case construction.Building:
		return "building"
	case construction.Research:
		return "research"
	case construction.Ship:
		return "ship"
	case construction.Defense:
		return "defense"
	default:
		return "unknown"
	}
}

// TechtreeHandler devuelve el árbol tecnológico completo con los requisitos
// sincronizados del original y el estado de cada elemento para el jugador
// (ShowTechtreePage).
func TechtreeHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)

		var planetID int64
		if raw := r.URL.Query().Get("planet_id"); raw != "" {
			planetID, _ = strconv.ParseInt(raw, 10, 64)
		}
		if planetID == 0 {
			dbpool.QueryRow(ctx, `SELECT COALESCE(main_planet_id, (SELECT id FROM planets WHERE user_id = $1 ORDER BY id LIMIT 1)) FROM users WHERE id = $1`, userID).Scan(&planetID)
		}

		var planet models.Planet
		if planetID != 0 {
			rows, err := dbpool.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 AND user_id = $2`, planetID, userID)
			if err == nil {
				if p, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet]); err == nil {
					planet = p
				}
			}
		}
		userRows, err := dbpool.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, userID)
		if err != nil {
			http.Error(w, "Error al consultar el usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(userRows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}

		lookup := requirementLevel(&planet, &user)
		type node struct {
			ID           int                       `json:"id"`
			Name         string                    `json:"name"`
			Kind         string                    `json:"kind"`
			Cost         construction.Resources    `json:"cost"`
			Factor       float64                   `json:"factor"`
			Requirements map[int]int               `json:"requirements"`
			Missing      []construction.Requirement `json:"missing"`
			Available    bool                      `json:"available"`
			Level        int                       `json:"level"`
		}
		all := construction.All()
		nodes := make([]node, 0, len(all))
		for _, e := range all {
			missing := construction.MissingRequirements(e.ID, lookup)
			reqs := construction.Requirements[e.ID]
			if reqs == nil {
				reqs = map[int]int{}
			}
			nodes = append(nodes, node{
				ID: e.ID, Name: e.Name, Kind: kindName(e.Kind),
				Cost: e.Cost, Factor: e.Factor, Requirements: reqs,
				Missing: missing, Available: len(missing) == 0, Level: lookup(e.ID),
			})
		}
		writeJSON(w, http.StatusOK, nodes)
	}
}

// BattleHallHandler devuelve el salón de batalla (ShowBattleHallPage/topkb).
func BattleHallHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		order := "units DESC"
		switch r.URL.Query().Get("order") {
		case "date":
			order = "created_at DESC"
		case "units_asc":
			order = "units ASC"
		case "date_asc":
			order = "created_at ASC"
		}
		rows, err := dbpool.Query(r.Context(), `SELECT id, attacker_id, attacker_name, defender_id,
			defender_name, target_planet_id, units, result, created_at
			FROM battle_hall ORDER BY `+order+` LIMIT 100`)
		if err != nil {
			http.Error(w, "Error al consultar el salón de batalla", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type entry struct {
			ID             int64     `json:"id"`
			AttackerID     int64     `json:"attacker_id"`
			AttackerName   string    `json:"attacker_name"`
			DefenderID     int64     `json:"defender_id"`
			DefenderName   string    `json:"defender_name"`
			TargetPlanetID *int64    `json:"target_planet_id"`
			Units          float64   `json:"units"`
			Result         string    `json:"result"`
			CreatedAt      time.Time `json:"created_at"`
		}
		list := make([]entry, 0)
		for rows.Next() {
			var e entry
			if err := rows.Scan(&e.ID, &e.AttackerID, &e.AttackerName, &e.DefenderID,
				&e.DefenderName, &e.TargetPlanetID, &e.Units, &e.Result, &e.CreatedAt); err != nil {
				http.Error(w, "Error al leer el salón de batalla", http.StatusInternalServerError)
				return
			}
			list = append(list, e)
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// BanListHandler lista las cuentas suspendidas (ShowBanListPage).
func BanListHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT id, username, COALESCE(banned_at, NOW())
			FROM users WHERE banned = TRUE ORDER BY COALESCE(banned_at, NOW()) DESC LIMIT 200`)
		if err != nil {
			http.Error(w, "Error al consultar la lista de baneos", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type ban struct {
			ID       int64     `json:"id"`
			Username string    `json:"username"`
			BannedAt time.Time `json:"banned_at"`
		}
		list := make([]ban, 0)
		for rows.Next() {
			var b ban
			if err := rows.Scan(&b.ID, &b.Username, &b.BannedAt); err != nil {
				http.Error(w, "Error al leer la lista de baneos", http.StatusInternalServerError)
				return
			}
			list = append(list, b)
		}
		writeJSON(w, http.StatusOK, list)
	}
}

type faqItem struct {
	Category string `json:"category"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// QuestionsHandler devuelve la FAQ del juego (ShowQuestionsPage).
func QuestionsHandler(w http.ResponseWriter, r *http.Request) {
	items := []faqItem{
		{"Inicio", "¿Cómo empiezo a jugar?", "Construye minas de metal, cristal y deuterio, mejora tu planta solar y desbloquea el laboratorio de investigación para avanzar por el árbol tecnológico."},
		{"Economía", "¿Cómo consigo materia oscura?", "Se obtiene en expediciones (misión 15), con el buscador de materia oscura (misión 11) o en eventos del servidor. El comerciante la consume para intercambiar recursos."},
		{"Flotas", "¿Qué son las misiones ACS?", "Un ataque coordinado (misión 2) agrupa varias flotas de tu alianza para impactar el mismo objetivo al mismo tiempo y repartir supervivientes y botín."},
		{"Flotas", "¿Qué hace el estacionamiento?", "La misión 5 (Stay) deja tus naves en un planeta propio o de tu alianza hasta que decidas retirarlas."},
		{"Defensa", "¿Cómo funcionan los misiles interplanetarios?", "La misión 10 lanza misiles (503) desde un silo nivel 4. Los interceptores (502) del defensor derriban un misil por unidad y el resto destruye defensas."},
		{"Cuenta", "¿Qué son los Puntos de Comando?", "Recibes 10 PC al día hasta un máximo de 30. Atacar a otro jugador cuesta 2 PC y espiarlo 0,5 PC; atacar objetivos PVE es gratis."},
		{"Cuenta", "¿Cómo activo el modo vacaciones?", "Desde Ajustes, siempre que no tengas flotas en vuelo. El modo vacaciones dura 7 días."},
	}
	writeJSON(w, http.StatusOK, items)
}

// ChangelogHandler devuelve las notas de versión (ShowChangelogPage).
func ChangelogHandler(w http.ResponseWriter, r *http.Request) {
	entries := []map[string]string{
		{"version": "2.0 Second Genesis", "date": "2026-12-22", "text": "Port completo en Go + SvelteKit + PostgreSQL: misiones del original (incluidas ACS, MIP, Stay y búsqueda de materia oscura), capa social, comerciante, salón de batalla, árbol tecnológico y panel de administración."},
		{"version": "1.8", "date": "2026-12-20", "text": "Oficiales 601-615 con bonos, requisitos sincronizados al 100%, explorador de galaxia, simulador de combate y estadísticas."},
		{"version": "1.0", "date": "2026-12-01", "text": "Núcleo jugable: recursos, edificios, investigación, astillero, flotas, combate, lunas, alianzas y PVE."},
	}
	writeJSON(w, http.StatusOK, entries)
}

// BoardRedirectHandler replica ShowBoardPage: redirige al foro configurado.
func BoardRedirectHandler(w http.ResponseWriter, r *http.Request) {
	forum := strings.TrimSpace(config.SettingsSnapshot().ForumURL)
	if forum == "" {
		http.Error(w, "Foro no configurado", http.StatusNotFound)
		return
	}
	http.Redirect(w, r, forum, http.StatusFound)
}

// ACSCreateHandler crea un grupo de ataque coordinado (aks del original).
func ACSCreateHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		var req struct {
			Name           string `json:"name"`
			TargetGalaxy   int    `json:"target_galaxy"`
			TargetSystem   int    `json:"target_system"`
			TargetPosition int    `json:"target_position"`
			PlanetType     int    `json:"planet_type"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if len(req.Name) < 1 || len(req.Name) > 50 {
			req.Name = "ACS"
		}
		if req.TargetGalaxy < 1 || req.TargetGalaxy > 9 || req.TargetSystem < 1 || req.TargetSystem > 400 ||
			req.TargetPosition < 1 || req.TargetPosition > 15 {
			http.Error(w, "Coordenadas inválidas", http.StatusBadRequest)
			return
		}
		if req.PlanetType != 1 && req.PlanetType != 3 {
			req.PlanetType = 1
		}
		var id int64
		if err := dbpool.QueryRow(ctx, `INSERT INTO fleet_groups
			(name, target_galaxy, target_system, target_position, target_planet_type, arrival_at, created_by)
			VALUES ($1,$2,$3,$4,$5,NOW(),$6) RETURNING id`,
			req.Name, req.TargetGalaxy, req.TargetSystem, req.TargetPosition, req.PlanetType, userID).Scan(&id); err != nil {
			http.Error(w, "Error al crear el grupo ACS", http.StatusInternalServerError)
			return
		}
		dbpool.Exec(ctx, `INSERT INTO fleet_group_members (group_id, user_id) VALUES ($1,$2)
			ON CONFLICT DO NOTHING`, id, userID)
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": id, "name": req.Name, "target_galaxy": req.TargetGalaxy,
			"target_system": req.TargetSystem, "target_position": req.TargetPosition,
			"planet_type": req.PlanetType,
		})
	}
}

// ACSListHandler lista los grupos ACS activos (con llegada futura o flotas en vuelo).
func ACSListHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := dbpool.Query(r.Context(), `SELECT g.id, g.name, g.target_galaxy, g.target_system,
			g.target_position, g.target_planet_type, g.arrival_at, g.created_by, u.username,
			(SELECT COUNT(*) FROM fleets f WHERE f.fleet_group = g.id AND f.status = 'outbound')
			FROM fleet_groups g JOIN users u ON u.id = g.created_by
			WHERE g.arrival_at > NOW() - INTERVAL '5 minutes'
			ORDER BY g.arrival_at LIMIT 50`)
		if err != nil {
			http.Error(w, "Error al consultar los grupos ACS", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type group struct {
			ID             int64     `json:"id"`
			Name           string    `json:"name"`
			TargetGalaxy   int       `json:"target_galaxy"`
			TargetSystem   int       `json:"target_system"`
			TargetPosition int       `json:"target_position"`
			PlanetType     int       `json:"planet_type"`
			ArrivalAt      time.Time `json:"arrival_at"`
			CreatedBy      int64     `json:"created_by"`
			CreatorName    string    `json:"creator_name"`
			Fleets         int       `json:"fleets"`
		}
		list := make([]group, 0)
		for rows.Next() {
			var g group
			if err := rows.Scan(&g.ID, &g.Name, &g.TargetGalaxy, &g.TargetSystem, &g.TargetPosition,
				&g.PlanetType, &g.ArrivalAt, &g.CreatedBy, &g.CreatorName, &g.Fleets); err != nil {
				http.Error(w, "Error al leer los grupos ACS", http.StatusInternalServerError)
				return
			}
			list = append(list, g)
		}
		writeJSON(w, http.StatusOK, list)
	}
}

// resolveFoundDM resuelve el buscador de materia oscura (misión 11).
func resolveFoundDM(ctx context.Context, tx pgx.Tx, f *fleetRow) (*WebSocketMessage, bool, error) {
	ships, err := ParseCounts(f.Ships)
	if err != nil {
		return nil, false, err
	}
	collectors := ships[220]
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	found := 0
	if float64(rng.Intn(101)) <= min(50.0, 30.0+float64(collectors)*0.25) {
		found = 423 + rng.Intn(1278-423+1)
		if _, err := tx.Exec(ctx, `UPDATE users SET darkmatter = darkmatter + $1 WHERE id = $2`, found, f.UserID); err != nil {
			return nil, false, err
		}
	}
	payload := map[string]interface{}{
		"fleet_id":   f.ID,
		"result":     "darkmatter_found",
		"darkmatter": found,
	}
	reportJSON, err := json.Marshal(payload)
	if err != nil {
		return nil, false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reports (user_id, type, planet_id, payload)
		VALUES ($1, 'darkmatter', $2, $3)`, f.UserID, f.StartPlanetID, string(reportJSON)); err != nil {
		return nil, false, err
	}
	return &WebSocketMessage{Type: "darkmatter_result", Payload: payload}, false, nil
}
