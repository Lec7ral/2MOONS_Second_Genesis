package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/mail"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// LostPasswordHandler genera un token de recuperación y envía el correo
// (ShowLostPasswordPage / Mail.class.php del original).
func LostPasswordHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email string `json:"email"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Email) == "" {
			http.Error(w, "Email inválido", http.StatusBadRequest)
			return
		}
		s := config.SettingsSnapshot()
		var userID int64
		var username, email string
		err := dbpool.QueryRow(r.Context(), `SELECT id, username, email FROM users WHERE LOWER(email) = LOWER($1)`,
			strings.TrimSpace(req.Email)).Scan(&userID, &username, &email)
		devToken := ""
		if err == nil {
			raw := make([]byte, 32)
			if _, err := rand.Read(raw); err != nil {
				http.Error(w, "Error al generar token", http.StatusInternalServerError)
				return
			}
			token := hex.EncodeToString(raw)
			if _, err := dbpool.Exec(r.Context(), `INSERT INTO password_resets (token_hash, user_id, expires_at)
				VALUES ($1, $2, NOW() + INTERVAL '2 hours')`, tokenHash(token), userID); err != nil {
				http.Error(w, "Error al crear recuperación", http.StatusInternalServerError)
				return
			}
			_ = mail.Send(s, email, "Recuperación de clave · 2MOONS",
				"Comandante "+username+",\n\nUsa este token para restablecer tu clave (válido 2 horas):\n"+token+"\n")
			if !mail.IsConfigured(s) {
				devToken = token
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Error al procesar la solicitud", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"message":   "Si el correo existe, se ha enviado un token de recuperación",
			"mail_sent": mail.IsConfigured(s),
			"dev_token": devToken,
		})
	}
}

// ResetPasswordHandler cambia la contraseña usando un token vigente.
func ResetPasswordHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Token    string `json:"token"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil ||
			len(strings.TrimSpace(req.Token)) < 32 || len(req.Password) < 8 {
			http.Error(w, "Token o contraseña inválidos (mínimo 8 caracteres)", http.StatusBadRequest)
			return
		}
		ctx := r.Context()
		var userID int64
		err := dbpool.QueryRow(ctx, `SELECT user_id FROM password_resets
			WHERE token_hash = $1 AND expires_at > NOW()`, tokenHash(strings.TrimSpace(req.Token))).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Token inválido o caducado", http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "Error al verificar token", http.StatusInternalServerError)
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			http.Error(w, "Error al procesar la contraseña", http.StatusInternalServerError)
			return
		}
		tx, err := dbpool.Begin(ctx)
		if err != nil {
			http.Error(w, "Error al iniciar transacción", http.StatusInternalServerError)
			return
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1 WHERE id = $2`, string(hash), userID); err != nil {
			http.Error(w, "Error al guardar contraseña", http.StatusInternalServerError)
			return
		}
		if _, err := tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id = $1`, userID); err != nil {
			http.Error(w, "Error al borrar token", http.StatusInternalServerError)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			http.Error(w, "Error al confirmar", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"message": "Contraseña restablecida"})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
