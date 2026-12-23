package game

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/auth"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/fleet"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/officier"
	"github.com/gorilla/mux"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func talentResourceBonus(faction *string, activeUntil *time.Time) float64 {
	if faction == nil {
		return 0
	}
	active := activeUntil != nil && activeUntil.After(time.Now())
	return officier.TalentResourceBonus(*faction, active)
}

func commanderActive(u *models.User) bool {
	return u != nil && u.CommanderUntil != nil && u.CommanderUntil.After(time.Now())
}

func maxBuildQueueFor(u *models.User) int {
	limit := config.SettingsSnapshot().MaxElementsBuild
	if commanderActive(u) {
		limit += 5
	}
	return limit
}

// TalentHandler devuelve el estado de talentos de la cuenta.
func TalentHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		rows, err := dbpool.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, userID)
		if err != nil {
			http.Error(w, "Error al consultar usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		points, err := userPoints(ctx, dbpool, userID)
		if err != nil {
			http.Error(w, "Error al calcular puntos", http.StatusInternalServerError)
			return
		}
		faction := ""
		if user.TalentFaction != nil {
			faction = *user.TalentFaction
		}
		active := user.TalentActiveUntil != nil && user.TalentActiveUntil.After(time.Now())
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"faction":        faction,
			"active":         active,
			"active_until":   user.TalentActiveUntil,
			"cooldown_until": user.TalentCooldownUntil,
			"account_level":  officier.AccountLevel(points),
			"points":         points,
			"unlock_level":   officier.TalentUnlockLevel,
			"unlocked":       officier.AccountLevel(points) >= officier.TalentUnlockLevel,
			"talents":        officier.Talents,
		})
	}
}

// TalentFactionHandler elige la facción interna (una sola vez, nivel 20).
func TalentFactionHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		var req struct {
			Faction string `json:"faction"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if _, ok := officier.TalentByID(req.Faction); !ok {
			http.Error(w, "Facción desconocida", http.StatusBadRequest)
			return
		}
		points, err := userPoints(ctx, dbpool, userID)
		if err != nil {
			http.Error(w, "Error al calcular puntos", http.StatusInternalServerError)
			return
		}
		if officier.AccountLevel(points) < officier.TalentUnlockLevel {
			http.Error(w, "Necesitas nivel de cuenta "+strconv.Itoa(officier.TalentUnlockLevel)+" para elegir facción",
				http.StatusForbidden)
			return
		}
		tag, err := dbpool.Exec(ctx, `UPDATE users SET talent_faction = $1
			WHERE id = $2 AND talent_faction IS NULL`, req.Faction, userID)
		if err != nil {
			http.Error(w, "Error al guardar facción", http.StatusInternalServerError)
			return
		}
		if tag.RowsAffected() == 0 {
			http.Error(w, "Ya elegiste una facción", http.StatusConflict)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"faction": req.Faction})
	}
}

// TalentActivateHandler activa la habilidad de facción con recarga de 24 h.
func TalentActivateHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		var faction *string
		var cooldown *time.Time
		if err := dbpool.QueryRow(ctx, `SELECT talent_faction, talent_cooldown_until FROM users WHERE id = $1`, userID).
			Scan(&faction, &cooldown); err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if faction == nil {
			http.Error(w, "Primero elige una facción", http.StatusBadRequest)
			return
		}
		talent, ok := officier.TalentByID(*faction)
		if !ok || talent.ActiveDuration <= 0 {
			http.Error(w, "Esta facción no tiene habilidad activa", http.StatusBadRequest)
			return
		}
		now := time.Now()
		if cooldown != nil && cooldown.After(now) {
			http.Error(w, "Habilidad en recarga hasta "+cooldown.Format(time.RFC3339), http.StatusConflict)
			return
		}
		activeUntil := now.Add(talent.ActiveDuration)
		cooldownUntil := now.Add(talent.Cooldown)
		if _, err := dbpool.Exec(ctx, `UPDATE users SET talent_active_until = $1, talent_cooldown_until = $2 WHERE id = $3`,
			activeUntil, cooldownUntil, userID); err != nil {
			http.Error(w, "Error al activar habilidad", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"faction": *faction, "active_until": activeUntil, "cooldown_until": cooldownUntil,
		})
	}
}

// TeleportHandler teletransporta recursos entre planetas propios (Liga Mercante, 5% comisión).
func TeleportHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		planetID, err := strconv.ParseInt(mux.Vars(r)["id"], 10, 64)
		if err != nil {
			http.Error(w, "ID de planeta inválido", http.StatusBadRequest)
			return
		}
		var req struct {
			TargetPlanetID int64   `json:"target_planet_id"`
			Metal          float64 `json:"metal"`
			Crystal        float64 `json:"crystal"`
			Deuterium      float64 `json:"deuterium"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.Metal < 0 || req.Crystal < 0 || req.Deuterium < 0 || req.Metal+req.Crystal+req.Deuterium <= 0 {
			http.Error(w, "Cantidades inválidas", http.StatusBadRequest)
			return
		}
		if req.TargetPlanetID <= 0 || req.TargetPlanetID == planetID {
			http.Error(w, "Planeta destino inválido", http.StatusBadRequest)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		userRows, err := tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1 FOR UPDATE`, userID)
		if err != nil {
			http.Error(w, "Error al consultar usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(userRows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if user.TalentFaction == nil || *user.TalentFaction != "mercante" {
			http.Error(w, "Solo la Liga Mercante puede teletransportar recursos", http.StatusForbidden)
			return
		}

		loadPlanet := func(id int64) (models.Planet, error) {
			rows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, id)
			if err != nil {
				return models.Planet{}, err
			}
			return pgx.CollectOneRow(rows, pgx.RowToStructByName[models.Planet])
		}
		source, err := loadPlanet(planetID)
		if err != nil || source.UserID != userID {
			http.Error(w, "Planeta origen no encontrado", http.StatusNotFound)
			return
		}
		target, err := loadPlanet(req.TargetPlanetID)
		if err != nil || target.UserID != userID {
			http.Error(w, "Planeta destino no encontrado", http.StatusNotFound)
			return
		}
		UpdatePlanetResources(&source, UserTechs(&user))
		UpdatePlanetResources(&target, UserTechs(&user))
		if source.Metal < req.Metal || source.Crystal < req.Crystal || source.Deuterium < req.Deuterium {
			http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
			return
		}
		const fee = 0.05
		source.Metal -= req.Metal
		source.Crystal -= req.Crystal
		source.Deuterium -= req.Deuterium
		target.Metal += req.Metal * (1 - fee)
		target.Crystal += req.Crystal * (1 - fee)
		target.Deuterium += req.Deuterium * (1 - fee)
		for _, p := range []*models.Planet{&source, &target} {
			if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(p)...); err != nil {
				http.Error(w, "Error al guardar recursos", http.StatusInternalServerError)
				return
			}
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"source_planet_id": planetID, "target_planet_id": req.TargetPlanetID,
			"received_metal": req.Metal * (1 - fee), "received_crystal": req.Crystal * (1 - fee),
			"received_deuterium": req.Deuterium * (1 - fee), "fee": fee,
		})
	}
}

// CommanderHandler gestiona la suscripción "Cuenta Commander" (sin ventajas de combate).
func CommanderHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		s := config.SettingsSnapshot()

		rows, err := dbpool.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1`, userID)
		if err != nil {
			http.Error(w, "Error al consultar usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
		if err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}

		if r.Method == http.MethodPost {
			cost := float64(s.CommanderCost)
			if user.DarkMatter < cost {
				http.Error(w, "Materia oscura insuficiente", http.StatusBadRequest)
				return
			}
			base := time.Now()
			if user.CommanderUntil != nil && user.CommanderUntil.After(base) {
				base = *user.CommanderUntil
			}
			until := base.Add(time.Duration(s.CommanderDays) * 24 * time.Hour)
			if _, err := dbpool.Exec(ctx, `UPDATE users SET darkmatter = darkmatter - $1, commander_until = $2 WHERE id = $3`,
				cost, until, userID); err != nil {
				http.Error(w, "Error al activar Commander", http.StatusInternalServerError)
				return
			}
			user.DarkMatter -= cost
			user.CommanderUntil = &until
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"active":      commanderActive(&user),
			"until":       user.CommanderUntil,
			"cost":        s.CommanderCost,
			"days":        s.CommanderDays,
			"darkmatter":  user.DarkMatter,
			"queue_slots": maxBuildQueueFor(&user),
			"perks":       []string{"+5 huecos en la cola de construcción", "Simulador de batalla integrado", "Atajos tácticos"},
		})
	}
}

var cosmeticSkins = []struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}{
	{"default", "Estándar"},
	{"lava", "Lava"},
	{"ice", "Hielo"},
	{"emerald", "Esmeralda"},
	{"gold", "Dorado"},
}

// CosmeticHandler lista y compra/activa cosméticos de planeta con materia oscura.
func CosmeticHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		s := config.SettingsSnapshot()
		var active string
		var darkmatter float64
		if err := dbpool.QueryRow(ctx, `SELECT cosmetic_skin, darkmatter FROM users WHERE id = $1`, userID).
			Scan(&active, &darkmatter); err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}

		if r.Method == http.MethodPost {
			var req struct {
				Skin string `json:"skin"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
				return
			}
			valid := false
			for _, skin := range cosmeticSkins {
				if skin.ID == req.Skin {
					valid = true
				}
			}
			if !valid {
				http.Error(w, "Cosmético desconocido", http.StatusBadRequest)
				return
			}
			if req.Skin != active {
				cost := 0.0
				if req.Skin != "default" {
					cost = float64(s.CosmeticCost)
				}
				if darkmatter < cost {
					http.Error(w, "Materia oscura insuficiente", http.StatusBadRequest)
					return
				}
				if _, err := dbpool.Exec(ctx, `UPDATE users SET cosmetic_skin = $1, darkmatter = darkmatter - $2 WHERE id = $3`,
					req.Skin, cost, userID); err != nil {
					http.Error(w, "Error al guardar cosmético", http.StatusInternalServerError)
					return
				}
				active = req.Skin
				darkmatter -= cost
			}
		}

		list := make([]map[string]interface{}, 0, len(cosmeticSkins))
		for _, skin := range cosmeticSkins {
			cost := s.CosmeticCost
			if skin.ID == "default" {
				cost = 0
			}
			list = append(list, map[string]interface{}{"id": skin.ID, "name": skin.Name, "cost": cost})
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"active": active, "darkmatter": darkmatter, "skins": list,
		})
	}
}

type sectorZeroState struct {
	Status          string     `json:"status"`
	AllianceID      *int64     `json:"alliance_id"`
	AllianceName    *string    `json:"alliance_name"`
	Resources       int64      `json:"resources"`
	TargetResources int64      `json:"target_resources"`
	SiegeEndsAt     *time.Time `json:"siege_ends_at"`
	WinnerAlliance  *int64     `json:"winner_alliance_id"`
	WinnerName      *string    `json:"winner_alliance_name"`
	AttacksRepelled int        `json:"attacks_repelled"`
	EndedAt         *time.Time `json:"ended_at"`
	Unlocked        bool       `json:"unlocked"`
	Era             int        `json:"era"`
}

func loadSectorZero(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}) (sectorZeroState, error) {
	var st sectorZeroState
	err := q.QueryRow(ctx, `SELECT sz.status, sz.alliance_id, a.name, sz.resources, sz.target_resources,
		sz.siege_ends_at, sz.winner_alliance_id, w.name, sz.attacks_repelled, sz.ended_at
		FROM sector_zero sz
		LEFT JOIN alliances a ON a.id = sz.alliance_id
		LEFT JOIN alliances w ON w.id = sz.winner_alliance_id
		WHERE sz.id = 1`).Scan(&st.Status, &st.AllianceID, &st.AllianceName, &st.Resources,
		&st.TargetResources, &st.SiegeEndsAt, &st.WinnerAlliance, &st.WinnerName,
		&st.AttacksRepelled, &st.EndedAt)
	return st, err
}

func advanceSectorZero(ctx context.Context, dbpool *pgxpool.Pool) error {
	var winner *int64
	err := dbpool.QueryRow(ctx, `UPDATE sector_zero SET status = 'victory',
		winner_alliance_id = alliance_id, ended_at = NOW(), updated_at = NOW()
		WHERE id = 1 AND status = 'siege' AND siege_ends_at IS NOT NULL AND siege_ends_at <= NOW()
		RETURNING winner_alliance_id`).Scan(&winner)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if winner != nil {
		// Medalla cosmética persistente para los miembros de la alianza vencedora.
		if _, err := dbpool.Exec(ctx, `UPDATE users SET medals = medals || '["Vencedor del Sector Cero"]'::jsonb
			WHERE alliance_id = $1 AND NOT (medals ? 'Vencedor del Sector Cero')`, *winner); err != nil {
			return err
		}
	}
	_, err = dbpool.Exec(ctx, `UPDATE sector_zero SET status = 'building', alliance_id = NULL,
		winner_alliance_id = NULL, resources = 0, siege_ends_at = NULL, ended_at = NULL, updated_at = NOW()
		WHERE id = 1 AND status = 'victory' AND ended_at IS NOT NULL AND ended_at <= NOW() - INTERVAL '7 days'`)
	return err
}

// SectorZeroHandler devuelve el estado del Sector Cero y la victoria de temporada.
func SectorZeroHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		_ = advanceSectorZero(ctx, dbpool)
		era, _, s := currentEra(ctx, dbpool)
		st, err := loadSectorZero(ctx, dbpool)
		if err != nil {
			http.Error(w, "Error al consultar Sector Cero", http.StatusInternalServerError)
			return
		}
		st.Era = era
		st.Unlocked = !s.EraEnabled || era >= 3
		writeJSON(w, http.StatusOK, st)
	}
}

// SectorZeroDonateHandler dona recursos de la alianza para construir la Antena Hiperespacial.
func SectorZeroDonateHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		var req struct {
			Metal     float64 `json:"metal"`
			Crystal   float64 `json:"crystal"`
			Deuterium float64 `json:"deuterium"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo inválido", http.StatusBadRequest)
			return
		}
		if req.Metal < 0 || req.Crystal < 0 || req.Deuterium < 0 || req.Metal+req.Crystal+req.Deuterium <= 0 {
			http.Error(w, "Cantidades inválidas", http.StatusBadRequest)
			return
		}
		era, _, s := currentEra(ctx, dbpool)
		if s.EraEnabled && era < 3 {
			http.Error(w, "El Sector Cero se desbloquea en la Era 3 (Supremacía)", http.StatusForbidden)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		rows, err := tx.Query(ctx, `SELECT `+models.UserColumns+` FROM users WHERE id = $1 FOR UPDATE`, userID)
		if err != nil {
			http.Error(w, "Error al consultar usuario", http.StatusInternalServerError)
			return
		}
		user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[models.User])
		if err != nil || user.AllianceID == nil {
			http.Error(w, "Debes pertenecer a una alianza para donar al Sector Cero", http.StatusBadRequest)
			return
		}
		if user.MainPlanetID == nil {
			http.Error(w, "No tienes planeta principal", http.StatusBadRequest)
			return
		}

		var status string
		var holder *int64
		if err := tx.QueryRow(ctx, `SELECT status, alliance_id FROM sector_zero WHERE id = 1 FOR UPDATE`).
			Scan(&status, &holder); err != nil {
			http.Error(w, "Error al consultar Sector Cero", http.StatusInternalServerError)
			return
		}
		if status != "building" {
			http.Error(w, "La Antena Hiperespacial ya está en asedio o completada", http.StatusConflict)
			return
		}
		if holder != nil && *holder != *user.AllianceID {
			http.Error(w, "Otra alianza ya está construyendo la Antena", http.StatusConflict)
			return
		}

		prows, err := tx.Query(ctx, `SELECT `+models.PlanetColumns+` FROM planets WHERE id = $1 FOR UPDATE`, *user.MainPlanetID)
		if err != nil {
			http.Error(w, "Error al consultar planeta", http.StatusInternalServerError)
			return
		}
		planet, err := pgx.CollectOneRow(prows, pgx.RowToStructByName[models.Planet])
		if err != nil {
			http.Error(w, "Planeta principal no encontrado", http.StatusNotFound)
			return
		}
		UpdatePlanetResources(&planet, UserTechs(&user))
		if planet.Metal < req.Metal || planet.Crystal < req.Crystal || planet.Deuterium < req.Deuterium {
			http.Error(w, "Recursos insuficientes", http.StatusBadRequest)
			return
		}
		planet.Metal -= req.Metal
		planet.Crystal -= req.Crystal
		planet.Deuterium -= req.Deuterium
		if _, err := tx.Exec(ctx, planetEconomyUpdate, planetEconomyArgs(&planet)...); err != nil {
			http.Error(w, "Error al guardar recursos", http.StatusInternalServerError)
			return
		}

		donated := int64(req.Metal + req.Crystal + req.Deuterium)
		target := int64(s.SectorZeroTarget)
		var resources int64
		if err := tx.QueryRow(ctx, `UPDATE sector_zero SET resources = resources + $1,
			target_resources = $2, alliance_id = $3, updated_at = NOW()
			WHERE id = 1 RETURNING resources`, donated, target, *user.AllianceID).Scan(&resources); err != nil {
			http.Error(w, "Error al registrar donación", http.StatusInternalServerError)
			return
		}
		if resources >= target {
			siegeEnds := time.Now().Add(time.Duration(s.SectorZeroSiegeDays) * 24 * time.Hour)
			if _, err := tx.Exec(ctx, `UPDATE sector_zero SET status = 'siege', siege_ends_at = $1,
				updated_at = NOW() WHERE id = 1`, siegeEnds); err != nil {
				http.Error(w, "Error al iniciar asedio", http.StatusInternalServerError)
				return
			}
		}
		st, err := loadSectorZero(ctx, tx)
		if err != nil {
			http.Error(w, "Error al leer Sector Cero", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		st.Era = era
		st.Unlocked = true
		writeJSON(w, http.StatusOK, st)
	}
}

func countsPower(ships, defenses map[int]int64) float64 {
	power := 0.0
	for id, count := range ships {
		if spec, ok := fleet.Ships[id]; ok {
			power += spec.Attack * float64(count)
		}
	}
	for id, count := range defenses {
		if spec, ok := fleet.Defenses[id]; ok {
			power += spec.Attack * float64(count)
		}
	}
	return power
}

// SectorZeroAttackHandler permite a otra alianza atacar la Antena durante el asedio.
func SectorZeroAttackHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		userID, _ := auth.GetUserIDFromContext(ctx)
		_ = advanceSectorZero(ctx, dbpool)

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		var status string
		var defenderAlliance *int64
		if err := tx.QueryRow(ctx, `SELECT status, alliance_id FROM sector_zero WHERE id = 1 FOR UPDATE`).
			Scan(&status, &defenderAlliance); err != nil {
			http.Error(w, "Error al consultar Sector Cero", http.StatusInternalServerError)
			return
		}
		if status != "siege" || defenderAlliance == nil {
			http.Error(w, "La Antena no está en asedio", http.StatusConflict)
			return
		}
		var attackerAlliance *int64
		var mainPlanet *int64
		if err := tx.QueryRow(ctx, `SELECT alliance_id, main_planet_id FROM users WHERE id = $1`, userID).
			Scan(&attackerAlliance, &mainPlanet); err != nil {
			http.Error(w, "Usuario no encontrado", http.StatusNotFound)
			return
		}
		if attackerAlliance == nil {
			http.Error(w, "Debes pertenecer a una alianza para atacar el Sector Cero", http.StatusBadRequest)
			return
		}
		if *attackerAlliance == *defenderAlliance {
			http.Error(w, "No puedes atacar la Antena de tu propia alianza", http.StatusBadRequest)
			return
		}
		if mainPlanet == nil {
			http.Error(w, "No tienes planeta principal", http.StatusBadRequest)
			return
		}

		var attackerShips, attackerDefs string
		if err := tx.QueryRow(ctx, `SELECT ships, defenses FROM planets WHERE id = $1`, *mainPlanet).
			Scan(&attackerShips, &attackerDefs); err != nil {
			http.Error(w, "Planeta principal no encontrado", http.StatusNotFound)
			return
		}
		aships, _ := ParseCounts(attackerShips)
		adefs, _ := ParseCounts(attackerDefs)
		attackerPower := countsPower(aships, adefs)

		rows, err := tx.Query(ctx, `SELECT p.ships, p.defenses FROM planets p
			JOIN users u ON u.id = p.user_id WHERE u.alliance_id = $1`, *defenderAlliance)
		if err != nil {
			http.Error(w, "Error al consultar defensa", http.StatusInternalServerError)
			return
		}
		defenderPower := 0.0
		for rows.Next() {
			var ships, defs string
			if err := rows.Scan(&ships, &defs); err != nil {
				rows.Close()
				http.Error(w, "Error al leer defensa", http.StatusInternalServerError)
				return
			}
			s, _ := ParseCounts(ships)
			d, _ := ParseCounts(defs)
			defenderPower += countsPower(s, d)
		}
		rows.Close()

		destroyed := attackerPower > defenderPower
		if destroyed {
			_, err = tx.Exec(ctx, `UPDATE sector_zero SET status = 'building', resources = 0,
				alliance_id = NULL, siege_ends_at = NULL, winner_alliance_id = NULL, ended_at = NULL,
				updated_at = NOW() WHERE id = 1`)
		} else {
			_, err = tx.Exec(ctx, `UPDATE sector_zero SET attacks_repelled = attacks_repelled + 1,
				updated_at = NOW() WHERE id = 1`)
		}
		if err != nil {
			http.Error(w, "Error al resolver ataque", http.StatusInternalServerError)
			return
		}
		st, err := loadSectorZero(ctx, tx)
		if err != nil {
			http.Error(w, "Error al leer Sector Cero", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"destroyed": destroyed, "attacker_power": math.Round(attackerPower),
			"defender_power": math.Round(defenderPower), "sector_zero": st,
		})
	}
}
