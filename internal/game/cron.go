package game

import (
	"context"
	"errors"
	"log"
	"strconv"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// StartCronWorker ejecuta los cronjobs diarios del original (Daily, InactiveMail,
// Referral y Statistic) una vez al día. El estado se guarda en cron_runs para
// no repetir el trabajo tras un reinicio.
func StartCronWorker(ctx context.Context, dbpool *pgxpool.Pool) {
	runDailyIfDue(ctx, dbpool)
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runDailyIfDue(ctx, dbpool)
		}
	}
}

func runDailyIfDue(ctx context.Context, dbpool *pgxpool.Pool) {
	var last time.Time
	err := dbpool.QueryRow(ctx, `INSERT INTO cron_runs (name, last_run) VALUES ('daily', NOW())
		ON CONFLICT (name) DO UPDATE SET last_run = NOW()
		WHERE cron_runs.last_run < NOW() - INTERVAL '24 hours'
		RETURNING last_run`).Scan(&last)
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil {
		log.Printf("Cron: no se pudo comprobar el cronjob diario: %v", err)
		return
	}
	if err := RunDailyCron(ctx, dbpool); err != nil {
		log.Printf("Cron: error en el cronjob diario: %v", err)
	}
}

// RunDailyCron agrupa los cronjobs del original:
//   - Daily: regenera Puntos de Comando (+10, tope 30), caduca vacaciones y ANALYZE.
//   - InactiveMail: marca inactive_mail a usuarios inactivos si mail_active está activo.
//   - Referral: paga la recompensa de materia oscura a los referidores.
//   - Statistic: las estadísticas se calculan en vivo; aquí se refresca el planner.
func RunDailyCron(ctx context.Context, dbpool *pgxpool.Pool) error {
	s := config.SettingsSnapshot()

	if _, err := dbpool.Exec(ctx, `UPDATE users SET command_points = LEAST(30, command_points + 10)
		WHERE username <> 'Renegados' AND command_points < 30`); err != nil {
		return err
	}
	if _, err := dbpool.Exec(ctx, `UPDATE users SET vacation_mode = FALSE, vacation_until = NULL
		WHERE vacation_mode = TRUE AND vacation_until IS NOT NULL AND vacation_until < NOW()`); err != nil {
		return err
	}

	if s.MailActive {
		tag, err := dbpool.Exec(ctx, `UPDATE users SET inactive_mail = TRUE
			WHERE inactive_mail = FALSE AND last_login < NOW() - ($1 * INTERVAL '1 day')`,
			s.InactiveMailDays)
		if err != nil {
			return err
		}
		log.Printf("Cron InactiveMail: %d usuarios marcados como inactivos", tag.RowsAffected())
	}

	if s.RefActive {
		if err := runReferralCron(ctx, dbpool, s); err != nil {
			return err
		}
	}

	// Sector Cero: asedio -> victoria (con medallas); victoria -> reset tras 7 días.
	if err := advanceSectorZero(ctx, dbpool); err != nil {
		return err
	}

	// Statistic/optimizeTables del original: estadísticas en vivo + ANALYZE.
	_, _ = dbpool.Exec(ctx, `ANALYZE`)
	return nil
}

func runReferralCron(ctx context.Context, dbpool *pgxpool.Pool, s config.Settings) error {
	rows, err := dbpool.Query(ctx, `SELECT id, username, ref_id FROM users
		WHERE ref_bonus = 1 AND ref_id IS NOT NULL`)
	if err != nil {
		return err
	}
	type candidate struct {
		id       int64
		username string
		refID    int64
	}
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.username, &c.refID); err != nil {
			rows.Close()
			return err
		}
		candidates = append(candidates, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	for _, c := range candidates {
		points, err := userPoints(ctx, dbpool, c.id)
		if err != nil {
			return err
		}
		if points < int64(s.RefMinPoints) {
			continue
		}
		var rewarded int
		if err := dbpool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE ref_id = $1 AND COALESCE(ref_bonus, 0) = 0`,
			c.refID).Scan(&rewarded); err != nil || rewarded >= s.RefMaxReferals {
			continue
		}
		tx, err := dbpool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET darkmatter = darkmatter + $1 WHERE id = $2`,
			float64(s.RefBonus), c.refID); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE users SET ref_bonus = 0 WHERE id = $1`, c.id); err != nil {
			tx.Rollback(ctx)
			return err
		}
		body := "Tu invitado " + c.username + " ha alcanzado " + strconv.Itoa(s.RefMinPoints) +
			" puntos. Has recibido " + strconv.Itoa(s.RefBonus) + " de materia oscura."
		if _, err := tx.Exec(ctx, `INSERT INTO messages (owner_id, sender_id, subject, body)
			VALUES ($1, $2, 'Recompensa de referido', $3)`, c.refID, c.id, body); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func userPoints(ctx context.Context, dbpool *pgxpool.Pool, userID int64) (int64, error) {
	var points int64
	err := dbpool.QueryRow(ctx, `SELECT
		(SELECT COUNT(*) FROM planets WHERE user_id = $1 AND is_moon = FALSE) * 1000
		+ COALESCE((SELECT SUM(metal_mine+crystal_mine+deuterium_synthesizer+solar_plant+fusion_plant+
			robot_factory+nano_factory+hangar+metal_storage+crystal_storage+deuterium_storage+
			laboratory+terraformer+university+alliance_depot+missile_silo+moon_base+phalanx+jump_gate)
			FROM planets WHERE user_id = $1 AND is_moon = FALSE), 0) * 100
		+ (spy_tech+computer_tech+military_tech+defence_tech+shield_tech+energy_tech+hyperspace_tech+
			combustion_tech+impulse_motor_tech+hyperspace_motor_tech+laser_tech+ionic_tech+buster_tech+
			intergalactic_tech+expedition_tech+graviton_tech) * 150
		FROM users WHERE id = $1`, userID).Scan(&points)
	if err != nil {
		return 0, err
	}
	// stat_settings del original: 1000 puntos por "unidad de coste".
	return points * 1000 / int64(config.SettingsSnapshot().StatSettings), nil
}
