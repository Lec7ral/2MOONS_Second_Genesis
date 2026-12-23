package auth

import (
	"context"
	"net/http"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/universe"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// EnsureAdminUser siembra la cuenta de administrador local (admin / admin)
// con un planeta principal jugable y garantiza que conserva permisos de administración.
func EnsureAdminUser(ctx context.Context, dbpool *pgxpool.Pool) error {
	hash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = dbpool.Exec(ctx, `INSERT INTO users (username, password_hash, email, auth_level)
		VALUES ('admin', $1, 'admin@local', 2)
		ON CONFLICT (username) DO UPDATE SET auth_level = 2, banned = FALSE`, string(hash))
	if err != nil {
		return err
	}

	var adminID int64
	var mainPlanet *int64
	if err := dbpool.QueryRow(ctx, `SELECT id, main_planet_id FROM users WHERE username = 'admin'`).
		Scan(&adminID, &mainPlanet); err != nil {
		return err
	}
	if mainPlanet != nil {
		return nil
	}

	tx, err := dbpool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	galaxy, system, position, err := universe.FindFreePosition(tx)
	if err != nil {
		return err
	}
	var planetID int64
	err = tx.QueryRow(ctx, `INSERT INTO planets
		(user_id, name, galaxy, system, position, diameter, field_max, temp_min, temp_max,
		 metal, crystal, deuterium, metal_mine, crystal_mine, deuterium_synthesizer, solar_plant,
		 robot_factory, hangar, laboratory, ships)
		VALUES ($1, 'Núcleo de Mando', $2, $3, $4, 12800, 163, -17, 23,
		 250000, 250000, 100000, 6, 6, 6, 8, 5, 6, 5, '{"202":5,"204":10,"208":1}'::jsonb)
		RETURNING id`, adminID, galaxy, system, position).Scan(&planetID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE users SET main_planet_id = $1 WHERE id = $2`, planetID, adminID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RequireAdmin rechaza a usuarios baneados o sin rango de administrador (auth_level >= 2).
func RequireAdmin(dbpool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserIDFromContext(r.Context())
			if !ok {
				http.Error(w, "No autenticado", http.StatusUnauthorized)
				return
			}
			var level int
			var banned bool
			err := dbpool.QueryRow(r.Context(), `SELECT auth_level, banned FROM users WHERE id = $1`, userID).
				Scan(&level, &banned)
			if err != nil {
				http.Error(w, "Usuario no encontrado", http.StatusUnauthorized)
				return
			}
			if banned {
				http.Error(w, "Cuenta suspendida", http.StatusForbidden)
				return
			}
			if level < 2 {
				http.Error(w, "Se requieren permisos de administrador", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
