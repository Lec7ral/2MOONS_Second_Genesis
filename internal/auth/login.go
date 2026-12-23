package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/config"
	"github.com/Lec7ral/2MOONS_Second_Genesis/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// JwtKey es la clave secreta para firmar los tokens. main la inicializa desde
// la configuración (JWT_SECRET) al arrancar.
var JwtKey []byte

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func LoginHandler(dbpool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Cuerpo de la petición inválido", http.StatusBadRequest)
			return
		}

		var user models.User
		sql := `SELECT id, password_hash, banned, auth_level FROM users WHERE username = $1`
		err := dbpool.QueryRow(context.Background(), sql, req.Username).
			Scan(&user.ID, &user.PasswordHash, &user.Banned, &user.AuthLevel)
		if err != nil {
			http.Error(w, "Usuario o contraseña incorrectos", http.StatusUnauthorized)
			return
		}
		s := config.SettingsSnapshot()
		if s.GameDisable && user.AuthLevel < 2 {
			http.Error(w, "Servidor cerrado: "+s.CloseReason, http.StatusForbidden)
			return
		}
		if user.Banned {
			http.Error(w, "Cuenta suspendida", http.StatusForbidden)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
		if err != nil {
			http.Error(w, "Usuario o contraseña incorrectos", http.StatusUnauthorized)
			return
		}

		expirationTime := time.Now().Add(24 * time.Hour)
		claims := &Claims{
			UserID: user.ID,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(expirationTime),
			},
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
		tokenString, err := token.SignedString(JwtKey)
		if err != nil {
			http.Error(w, "Error al generar el token", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"token": tokenString,
		})
	}
}
