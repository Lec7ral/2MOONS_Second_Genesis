package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/universe"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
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
		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar la transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)

		userSQL := `INSERT INTO users (username, password_hash, email) VALUES ($1, $2, $3) RETURNING id`
		var userID int64
		err = tx.QueryRow(ctx, userSQL, req.Username, string(hashedPassword), req.Email).Scan(&userID)
		if err != nil {
			http.Error(w, "No se pudo crear el usuario (¿nombre o email ya en uso?)", http.StatusConflict)
			return
		}

		galaxy, system, position, err := universe.FindFreePosition(tx)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error al encontrar posición para el planeta: %v", err), http.StatusInternalServerError)
			return
		}

		planetSQL := `
			INSERT INTO planets (user_id, name, galaxy, system, position, diameter, field_max, temp_min, temp_max, metal, crystal, deuterium)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id`
		var planetID int64
		err = tx.QueryRow(ctx, planetSQL,
			userID, "Planeta Principal", galaxy, system, position,
			12800, 163, -17, 23, 500, 500, 0,
		).Scan(&planetID)
		if err != nil {
			http.Error(w, fmt.Sprintf("No se pudo crear el planeta: %v", err), http.StatusInternalServerError)
			return
		}

		updateUserSQL := `UPDATE users SET main_planet_id = $1 WHERE id = $2`
		_, err = tx.Exec(ctx, updateUserSQL, planetID, userID)
		if err != nil {
			http.Error(w, fmt.Sprintf("No se pudo actualizar el planeta principal del usuario: %v", err), http.StatusInternalServerError)
			return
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
