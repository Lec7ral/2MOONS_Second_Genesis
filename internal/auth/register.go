package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/universe"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Ref      string `json:"ref"` // nombre del referidor (opcional)
	Lang     string `json:"lang"`
}

func (r RegisterRequest) validate() error {
	r.Username = strings.TrimSpace(r.Username)
	if len(r.Username) < 3 || len(r.Username) > 32 {
		return fmt.Errorf("el usuario debe tener entre 3 y 32 caracteres")
	}
	if _, err := mail.ParseAddress(r.Email); err != nil {
		return fmt.Errorf("email inválido")
	}
	if len(r.Password) < 8 {
		return fmt.Errorf("la contraseña debe tener al menos 8 caracteres")
	}
	return nil
}

func RegisterHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}
		req.Username = strings.TrimSpace(req.Username)

		if err := req.validate(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Error al procesar la contraseña", http.StatusInternalServerError)
			return
		}

		ctx := context.Background()
		s := config.SettingsSnapshot()
		if s.GameDisable {
			http.Error(w, "Servidor cerrado: "+s.CloseReason, http.StatusForbidden)
			return
		}
		if !s.RegistrationOpen {
			http.Error(w, "El registro está cerrado por administración", http.StatusForbidden)
			return
		}

		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		var playerCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&playerCount); err != nil {
			http.Error(w, "Error al comprobar el aforo del servidor", http.StatusInternalServerError)
			return
		}
		if playerCount >= s.MaxPlayers {
			http.Error(w, "El servidor ha alcanzado el máximo de comandantes", http.StatusForbidden)
			return
		}

		lang := strings.ToLower(strings.TrimSpace(req.Lang))
		if len(lang) != 2 {
			lang = "es"
		}
		userSQL := `INSERT INTO users (username, password_hash, email, lang) VALUES ($1, $2, $3, $4) RETURNING id`
		var userID int64
		err = tx.QueryRow(ctx, userSQL, req.Username, string(hashedPassword), req.Email, lang).Scan(&userID)
		if err != nil {
			http.Error(w, "No se pudo crear el usuario (¿nombre o email ya en uso?)", http.StatusConflict)
			return
		}

		galaxy, system, position, err := universe.FindFreePositionRange(tx, s.MaxGalaxy, s.MaxSystem, universe.MaxPlanet)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error al encontrar posición para el planeta: %v", err), http.StatusInternalServerError)
			return
		}

		planetSQL := `
			INSERT INTO planets (user_id, name, galaxy, system, position, diameter, field_max, temp_min, temp_max, metal, crystal, deuterium)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id`
		var planetID int64
		diameter := int(float64(12800) * s.PlanetFactor)
		err = tx.QueryRow(ctx, planetSQL,
			userID, "Planeta Principal", galaxy, system, position,
			diameter, s.InitialFields, -17, 23, s.MetalStart, s.CrystalStart, s.DeuteriumStart,
		).Scan(&planetID)
		if err != nil {
			http.Error(w, fmt.Sprintf("No se pudo crear el planeta: %v", err), http.StatusInternalServerError)
			return
		}

		updateUserSQL := `UPDATE users SET main_planet_id = $1, darkmatter = $2 WHERE id = $3`
		_, err = tx.Exec(ctx, updateUserSQL, planetID, s.DarkmatterStart, userID)
		if err != nil {
			http.Error(w, fmt.Sprintf("No se pudo actualizar el planeta principal del usuario: %v", err), http.StatusInternalServerError)
			return
		}

		if ref := strings.TrimSpace(req.Ref); ref != "" && strings.EqualFold(ref, req.Username) == false {
			var refID int64
			if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE LOWER(username) = LOWER($1) AND username <> 'Renegados'`, ref).Scan(&refID); err == nil {
				if _, err := tx.Exec(ctx, `UPDATE users SET ref_id = $1, ref_bonus = 1 WHERE id = $2`, refID, userID); err != nil {
					http.Error(w, "Error al registrar el referido", http.StatusInternalServerError)
					return
				}
			}
		}

		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar la transacción", http.StatusInternalServerError)
			return
		}

		fmt.Printf("Nuevo usuario registrado: %s (ID: %d) con planeta (ID: %d) en [%d:%d:%d]\n", req.Username, userID, planetID, galaxy, system, position)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "Usuario y planeta creados exitosamente"})
	}
}
