package game

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/combat"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/construction"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// galaxyEntry es una posición del sistema solar.
type galaxyEntry struct {
	Position      int     `json:"position"`
	PlanetID      *int64  `json:"planet_id"`
	PlanetName    string  `json:"planet_name"`
	IsMoon        bool    `json:"is_moon"`
	MoonName      string  `json:"moon_name"`
	UserID        *int64  `json:"user_id"`
	Username      string  `json:"username"`
	AllianceTag   string  `json:"alliance_tag"`
	IsPve         bool    `json:"is_pve"`
	DebrisMetal   float64 `json:"debris_metal"`
	DebrisCrystal float64 `json:"debris_crystal"`
}

// GalaxyHandler devuelve las 15 posiciones de un sistema (ShowGalaxyPage).
func GalaxyHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		galaxy, err := strconv.Atoi(mux.Vars(r)["galaxy"])
		if err != nil || galaxy < 1 || galaxy > 9 {
			http.Error(w, "Galaxia inválida", http.StatusBadRequest)
			return
		}
		system, err := strconv.Atoi(mux.Vars(r)["system"])
		if err != nil || system < 1 || system > 400 {
			http.Error(w, "Sistema inválido", http.StatusBadRequest)
			return
		}

		rows, err := dbpool.Query(r.Context(), `SELECT p.position, p.id, p.name, p.is_moon,
			p.user_id, u.username, COALESCE(a.tag, ''), t.planet_id IS NOT NULL,
			p.debris_metal, p.debris_crystal
			FROM planets p
			JOIN users u ON u.id = p.user_id
			LEFT JOIN alliances a ON a.id = u.alliance_id
			LEFT JOIN pve_targets t ON t.planet_id = p.id
			WHERE p.galaxy = $1 AND p.system = $2
			ORDER BY p.planet_type, p.position`, galaxy, system)
		if err != nil {
			http.Error(w, "Error al consultar la galaxia", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		entries := make([]galaxyEntry, 15)
		for i := range entries {
			entries[i].Position = i + 1
		}
		for rows.Next() {
			var (
				pos      int
				id       int64
				name     string
				isMoon   bool
				userID   int64
				uname    string
				atag     string
				isPve    bool
				dMetal   float64
				dCrystal float64
			)
			if err := rows.Scan(&pos, &id, &name, &isMoon, &userID, &uname, &atag, &isPve, &dMetal, &dCrystal); err != nil {
				http.Error(w, "Error al leer la galaxia", http.StatusInternalServerError)
				return
			}
			if pos < 1 || pos > 15 {
				continue
			}
			e := &entries[pos-1]
			e.PlanetID = &id
			e.UserID = &userID
			e.Username = uname
			e.AllianceTag = atag
			e.IsPve = isPve
			e.DebrisMetal = dMetal
			e.DebrisCrystal = dCrystal
			if isMoon {
				e.MoonName = name
			} else {
				e.PlanetName = name
			}
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer la galaxia", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{"galaxy": galaxy, "system": system, "positions": entries})
	}
}

// RenamePlanetHandler cambia el nombre de un planeta propio (ShowSettingsPage).
func RenamePlanetHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No autenticado", http.StatusUnauthorized)
			return
		}
		planetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if len(req.Name) < 1 || len(req.Name) > 100 {
			http.Error(w, "Nombre inválido (1-100 caracteres)", http.StatusBadRequest)
			return
		}
		tag, err := dbpool.Exec(r.Context(), `UPDATE planets SET name = $1 WHERE id = $2 AND user_id = $3`,
			req.Name, planetID, userID)
		if err != nil {
			http.Error(w, "Error al renombrar", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Planeta no encontrado", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"name": req.Name})
	}
}

// MessagesHandler gestiona la mensajería privada (ShowMessagesPage).
func MessagesHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No autenticado", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			var req struct {
				ToUsername string `json:"to_username"`
				Subject    string `json:"subject"`
				Body       string `json:"body"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			req.Subject = strings.TrimSpace(req.Subject)
			req.Body = strings.TrimSpace(req.Body)
			if req.ToUsername == "" || req.Subject == "" || req.Body == "" {
				http.Error(w, "Destinatario, asunto y mensaje son obligatorios", http.StatusBadRequest)
				return
			}
			if len(req.Subject) > 100 || len(req.Body) > 4000 {
				http.Error(w, "Mensaje demasiado largo", http.StatusBadRequest)
				return
			}
			var toID int64
			err := dbpool.QueryRow(r.Context(), `SELECT id FROM users WHERE username = $1 AND banned = FALSE`, req.ToUsername).Scan(&toID)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Destinatario no encontrado", http.StatusNotFound)
				return
			}
			if err != nil {
				http.Error(w, "Error al buscar destinatario", http.StatusInternalServerError)
				return
			}
			if _, err := dbpool.Exec(r.Context(), `INSERT INTO messages (owner_id, sender_id, subject, body)
				VALUES ($1, $2, $3, $4)`, toID, userID, req.Subject, req.Body); err != nil {
				http.Error(w, "Error al enviar el mensaje", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			return
		}

		rows, err := dbpool.Query(r.Context(), `SELECT m.id, m.sender_id, u.username, m.subject,
			m.body, m.read_at, m.created_at FROM messages m
			JOIN users u ON u.id = m.sender_id
			WHERE m.owner_id = $1 ORDER BY m.id DESC LIMIT 50`, userID)
		if err != nil {
			http.Error(w, "Error al consultar mensajes", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type msgView struct {
			ID        int64      `json:"id"`
			SenderID  int64      `json:"sender_id"`
			Sender    string     `json:"sender"`
			Subject   string     `json:"subject"`
			Body      string     `json:"body"`
			ReadAt    *time.Time `json:"read_at"`
			CreatedAt time.Time  `json:"created_at"`
		}
		list := make([]msgView, 0)
		for rows.Next() {
			var m msgView
			if err := rows.Scan(&m.ID, &m.SenderID, &m.Sender, &m.Subject, &m.Body, &m.ReadAt, &m.CreatedAt); err != nil {
				http.Error(w, "Error al leer mensajes", http.StatusInternalServerError)
				return
			}
			list = append(list, m)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer mensajes", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	}
}

// DeleteMessageHandler elimina un mensaje propio.
func DeleteMessageHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No autenticado", http.StatusUnauthorized)
			return
		}
		id, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID inválido", http.StatusBadRequest)
			return
		}
		if _, err := dbpool.Exec(r.Context(), `DELETE FROM messages WHERE id = $1 AND owner_id = $2`, id, userID); err != nil {
			http.Error(w, "Error al eliminar", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// NotesHandler gestiona las notas privadas del jugador (ShowNotesPage).
func NotesHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := auth.GetUserIDFromContext(r.Context())
		if !ok {
			http.Error(w, "No autenticado", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost {
			var req struct{ Title, Body string }
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			req.Title = strings.TrimSpace(req.Title)
			if req.Title == "" || len(req.Title) > 100 || len(req.Body) > 4000 {
				http.Error(w, "Nota inválida", http.StatusBadRequest)
				return
			}
			if _, err := dbpool.Exec(r.Context(), `INSERT INTO notes (user_id, title, body) VALUES ($1, $2, $3)`,
				userID, req.Title, req.Body); err != nil {
				http.Error(w, "Error al guardar la nota", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusCreated)
			return
		}
		rows, err := dbpool.Query(r.Context(), `SELECT id, title, body, created_at FROM notes
			WHERE user_id = $1 ORDER BY id DESC LIMIT 50`, userID)
		if err != nil {
			http.Error(w, "Error al consultar notas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type noteView struct {
			ID        int64     `json:"id"`
			Title     string    `json:"title"`
			Body      string    `json:"body"`
			CreatedAt time.Time `json:"created_at"`
		}
		list := make([]noteView, 0)
		for rows.Next() {
			var n noteView
			if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.CreatedAt); err != nil {
				http.Error(w, "Error al leer notas", http.StatusInternalServerError)
				return
			}
			list = append(list, n)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	}
}

// StatisticsHandler calcula el ranking de comandantes (ShowStatisticsPage).
func StatisticsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := config.SettingsSnapshot()
		hideStaff := s.Stat == 1 || s.Stat == 2
		query := `WITH building_points AS (
			SELECT p.user_id, COUNT(*) AS planets,
				COALESCE(SUM(
					p.metal_mine + p.crystal_mine + p.deuterium_synthesizer + p.solar_plant +
					p.fusion_plant + p.robot_factory + p.nano_factory + p.hangar +
					p.metal_storage + p.crystal_storage + p.deuterium_storage + p.laboratory
				), 0) AS building_levels
			FROM planets p WHERE p.is_moon = FALSE GROUP BY p.user_id
		), tech_points AS (
			SELECT u.id,
				u.spy_tech + u.computer_tech + u.military_tech + u.defence_tech + u.shield_tech +
				u.energy_tech + u.hyperspace_tech + u.combustion_tech + u.impulse_motor_tech +
				u.hyperspace_motor_tech + u.laser_tech + u.ionic_tech + u.buster_tech +
				u.intergalactic_tech + u.expedition_tech + u.graviton_tech AS tech_levels
			FROM users u
		)
		SELECT u.id, u.username, COALESCE(a.tag, ''),
			COALESCE(bp.planets, 0), COALESCE(bp.building_levels, 0), tp.tech_levels
		FROM users u
		JOIN tech_points tp ON tp.id = u.id
		LEFT JOIN building_points bp ON bp.user_id = u.id
		LEFT JOIN alliances a ON a.id = u.alliance_id
		WHERE u.username <> 'Renegados' AND u.banned = FALSE`
		if hideStaff {
			query += ` AND u.auth_level < ` + strconv.Itoa(s.StatLevel)
		}
		query += ` ORDER BY (COALESCE(bp.building_levels, 0) + tp.tech_levels) DESC, u.id LIMIT 50`
		rows, err := dbpool.Query(r.Context(), query)
		if err != nil {
			http.Error(w, "Error al consultar estadísticas", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		type statRow struct {
			Rank           int    `json:"rank"`
			UserID         int64  `json:"user_id"`
			Username       string `json:"username"`
			AllianceTag    string `json:"alliance_tag"`
			Planets        int    `json:"planets"`
			BuildingLevels int    `json:"building_levels"`
			TechLevels     int    `json:"tech_levels"`
			Points         int    `json:"points"`
		}
		list := make([]statRow, 0)
		rank := 0
		for rows.Next() {
			var s statRow
			if err := rows.Scan(&s.UserID, &s.Username, &s.AllianceTag, &s.Planets, &s.BuildingLevels, &s.TechLevels); err != nil {
				http.Error(w, "Error al leer estadísticas", http.StatusInternalServerError)
				return
			}
			rank++
			s.Rank = rank
			s.Points = s.BuildingLevels*100 + s.TechLevels*150 + s.Planets*1000
			list = append(list, s)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	}
}

// CombatSimulateHandler resuelve una batalla hipotética sin tocar la BD (ShowBattleSimulatorPage).
func CombatSimulateHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AttackerShips    map[int]int64 `json:"attacker_ships"`
		DefenderShips    map[int]int64 `json:"defender_ships"`
		DefenderDefenses map[int]int64 `json:"defender_defenses"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
		return
	}
	if len(req.AttackerShips) == 0 {
		http.Error(w, "Indica al menos una nave atacante", http.StatusBadRequest)
		return
	}
	for id := range req.AttackerShips {
		if _, ok := construction.Get(id); !ok {
			http.Error(w, "Nave atacante desconocida", http.StatusBadRequest)
			return
		}
	}
	defender := MergeCounts(req.DefenderShips, req.DefenderDefenses)
	result := combat.Resolve(combat.NewSide(req.AttackerShips), combat.NewSide(defender),
		combat.DefaultConfig(), rand.New(rand.NewSource(time.Now().UnixNano())))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// StartCleanerWorker ejecuta la limpieza diaria (CleanerCronjob del original).
func StartCleanerWorker(ctx context.Context, dbpool *pgxpool.Pool) {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		clean(ctx, dbpool)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func clean(ctx context.Context, dbpool *pgxpool.Pool) {
	s := config.SettingsSnapshot()
	oldDays := s.DelOldstuff
	if _, err := dbpool.Exec(ctx, `DELETE FROM events WHERE processed_at IS NOT NULL AND processed_at < NOW() - ($1 * INTERVAL '1 day')`, oldDays); err != nil {
		return
	}
	if _, err := dbpool.Exec(ctx, `DELETE FROM fleets WHERE status = 'done' AND COALESCE(return_at, arrival_at) < NOW() - ($1 * INTERVAL '1 day')`, oldDays); err != nil {
		return
	}
	if s.MessageDeleteBehavior == 1 {
		dbpool.Exec(ctx, `DELETE FROM messages WHERE created_at < NOW() - ($1 * INTERVAL '1 day')`, s.MessageDeleteDays)
	} else {
		dbpool.Exec(ctx, `DELETE FROM messages WHERE read_at IS NOT NULL AND read_at < NOW() - ($1 * INTERVAL '1 day')`, s.MessageDeleteDays)
	}
}
