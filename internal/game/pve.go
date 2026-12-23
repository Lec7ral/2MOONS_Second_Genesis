package game

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/pve"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/universe"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// pveTargetCount es cuántos objetivos Renegados se mantienen activos.
const pveTargetCount = 10

// era2PveDifficulty marca las "Ruinas Antiguas" de alto riesgo (Era 2 del GDD).
const era2PveDifficulty = 21

// RenegadeUser es el nombre del usuario NPC dueño de los objetivos PVE.
const RenegadeUser = "Renegados"

// EnsurePveTargets crea el usuario NPC y mantiene objetivos Renegados activos.
// El advisory lock permite ejecutarlo desde varias instancias sin duplicar.
func EnsurePveTargets(ctx context.Context, dbpool *pgxpool.Pool) error {
	tx, err := dbpool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('pve_targets'))`); err != nil {
		return err
	}

	var npcID int64
	err = tx.QueryRow(ctx, `INSERT INTO users (username, password_hash, email, auth_level)
		VALUES ($1, '!', 'renegados@local', 3)
		ON CONFLICT (username) DO NOTHING RETURNING id`, RenegadeUser).Scan(&npcID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `SELECT id FROM users WHERE username = $1`, RenegadeUser).Scan(&npcID)
	}
	if err != nil {
		return err
	}

	var active int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM pve_targets WHERE respawn_at IS NULL`).Scan(&active); err != nil {
		return err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := active; i < pveTargetCount; i++ {
		galaxy, system, position, err := universe.FindFreePosition(tx)
		if err != nil {
			return err
		}

		difficulty := 1 + rng.Intn(pve.MaxDifficulty)
		target := pve.Generate(difficulty, rng)
		shipsJSON, err := EncodeCounts(target.Ships)
		if err != nil {
			return err
		}
		defensesJSON, err := EncodeCounts(target.Defenses)
		if err != nil {
			return err
		}

		var planetID int64
		err = tx.QueryRow(ctx, `INSERT INTO planets
			(user_id, name, galaxy, system, position, planet_type, diameter, field_max,
			 temp_min, temp_max, metal, crystal, deuterium, ships, defenses)
			VALUES ($1, $2, $3, $4, $5, 1, 12800, 163, -17, 23, $6, $7, $8, $9, $10)
			RETURNING id`,
			npcID, fmt.Sprintf("Colonia Renegada %d", difficulty), galaxy, system, position,
			target.Metal, target.Crystal, target.Deuterium, shipsJSON, defensesJSON).Scan(&planetID)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(ctx, `INSERT INTO pve_targets (planet_id, difficulty) VALUES ($1, $2)`,
			planetID, difficulty); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// StartPveMaintainer mantiene el número de objetivos Renegados periódicamente.
func StartPveMaintainer(ctx context.Context, dbpool *pgxpool.Pool) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		if err := EnsurePveTargets(ctx, dbpool); err != nil {
			log.Printf("PVE: no se pudieron preparar los objetivos: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// PveTargetsHandler lista los objetivos Renegados.
func PveTargetsHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		era, _, s := currentEra(r.Context(), dbpool)
		maxDifficulty := pve.MaxDifficulty
		if s.EraEnabled && era < 2 {
			maxDifficulty = era2PveDifficulty - 1
		}
		rows, err := dbpool.Query(r.Context(), `SELECT p.id, p.name, p.galaxy, p.system, p.position,
			t.difficulty, t.respawn_at
			FROM pve_targets t JOIN planets p ON p.id = t.planet_id
			ORDER BY t.difficulty`)
		if err != nil {
			http.Error(w, "Error al consultar los objetivos PVE", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type targetView struct {
			PlanetID   int64      `json:"planet_id"`
			Name       string     `json:"name"`
			Galaxy     int        `json:"galaxy"`
			System     int        `json:"system"`
			Position   int        `json:"position"`
			Difficulty int        `json:"difficulty"`
			RespawnAt  *time.Time `json:"respawn_at"`
		}

		targets := make([]targetView, 0)
		for rows.Next() {
			var target targetView
			if err := rows.Scan(&target.PlanetID, &target.Name, &target.Galaxy, &target.System,
				&target.Position, &target.Difficulty, &target.RespawnAt); err != nil {
				http.Error(w, "Error al leer los objetivos PVE", http.StatusInternalServerError)
				return
			}
			if target.Difficulty > maxDifficulty {
				continue
			}
			targets = append(targets, target)
		}
		if err := rows.Err(); err != nil {
			http.Error(w, "Error al leer los objetivos PVE", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(targets)
	}
}

// completePveRespawn regenera un objetivo Renegado derrotado.
func completePveRespawn(ctx context.Context, tx pgx.Tx, ev *gameEvent) (*WebSocketMessage, error) {
	var payload struct {
		PlanetID int64 `json:"planet_id"`
	}
	if err := json.Unmarshal(ev.Payload, &payload); err != nil {
		return nil, err
	}

	var difficulty int
	err := tx.QueryRow(ctx, `SELECT difficulty FROM pve_targets WHERE planet_id = $1 FOR UPDATE`,
		payload.PlanetID).Scan(&difficulty)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var planetID int64
	err = tx.QueryRow(ctx, `SELECT id FROM planets WHERE id = $1 FOR UPDATE`, payload.PlanetID).Scan(&planetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	target := pve.Generate(difficulty, rng)
	shipsJSON, err := EncodeCounts(target.Ships)
	if err != nil {
		return nil, err
	}
	defensesJSON, err := EncodeCounts(target.Defenses)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `UPDATE planets SET ships = $1, defenses = $2, metal = $3,
		crystal = $4, deuterium = $5 WHERE id = $6`,
		shipsJSON, defensesJSON, target.Metal, target.Crystal, target.Deuterium, planetID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE pve_targets SET respawn_at = NULL WHERE planet_id = $1`, planetID); err != nil {
		return nil, err
	}

	return nil, nil
}

// pveReward otorga aleaciones al atacante si ganó y programa el respawn si el
// objetivo Renegado fue derrotado. Devuelve las aleaciones ganadas.
func pveReward(ctx context.Context, tx pgx.Tx, targetPlanetID, attackerUserID int64, attackerWon, defenderWiped bool) (float64, *time.Time, error) {
	var difficulty int
	err := tx.QueryRow(ctx, `SELECT difficulty FROM pve_targets WHERE planet_id = $1 FOR UPDATE`, targetPlanetID).
		Scan(&difficulty)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, nil // no es un objetivo PVE
	}
	if err != nil {
		return 0, nil, err
	}

	alloys := 0.0
	if attackerWon {
		alloys = pve.AlloyReward(difficulty)
		if _, err := tx.Exec(ctx, `UPDATE users SET alloys = alloys + $1 WHERE id = $2`, alloys, attackerUserID); err != nil {
			return 0, nil, err
		}
	}

	if !defenderWiped {
		return alloys, nil, nil
	}

	respawnAt := time.Now().Add(pve.RespawnDelay(difficulty))
	commandTag, err := tx.Exec(ctx, `UPDATE pve_targets SET respawn_at = $1 WHERE planet_id = $2 AND respawn_at IS NULL`,
		respawnAt, targetPlanetID)
	if err != nil {
		return 0, nil, err
	}
	if commandTag.RowsAffected() > 0 {
		if _, err := tx.Exec(ctx, `INSERT INTO events (user_id, planet_id, type, payload, due_at)
			VALUES ($1, $2, 'pve_respawn', jsonb_build_object('planet_id', $3::bigint), $4)`,
			attackerUserID, targetPlanetID, targetPlanetID, respawnAt); err != nil {
			return 0, nil, err
		}
		return alloys, &respawnAt, nil
	}

	return alloys, nil, nil
}
