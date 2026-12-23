// Package config centraliza la configuración del servidor leída de variables
// de entorno, con valores por defecto para desarrollo local.
package config

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contiene toda la configuración del servidor.
type Config struct {
	AppEnv         string
	DatabaseURL    string
	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	JWTSecret      string
	Port           string
	FleetSpeed     float64
	GateWait       time.Duration
	AllowedOrigins  []string
	VAPIDPrivateKey string
	VAPIDSubject    string
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// loadDotEnv carga .env del directorio actual sin sobrescribir variables ya
// definidas en el entorno (stdlib, sin dependencias externas).
func loadDotEnv() {
	file, err := os.Open(".env")
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, strings.TrimSpace(value))
		}
	}
}

// Load lee la configuración del entorno. En desarrollo, si no hay .env, usa
// valores locales por defecto.
func Load() (Config, error) {
	loadDotEnv()
	cfg := Config{
		AppEnv:        getenv("APP_ENV", "development"),
		DatabaseURL:   getenv("DATABASE_URL", "postgresql://postgres:ok@localhost:5432/2moon_sg"),
		RedisAddr:     getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		Port:           getenv("PORT", "8080"),
		VAPIDPrivateKey: os.Getenv("VAPID_PRIVATE_KEY"),
		VAPIDSubject:    os.Getenv("VAPID_SUBJECT"),
	}
	cfg.RedisDB, _ = strconv.Atoi(getenv("REDIS_DB", "0"))
	cfg.FleetSpeed, _ = strconv.ParseFloat(getenv("FLEET_SPEED", "2500"), 64)
	gateWaitSeconds, _ := strconv.Atoi(getenv("GATE_WAIT_SECONDS", "3600"))
	cfg.GateWait = time.Duration(gateWaitSeconds) * time.Second

	for _, origin := range strings.Split(getenv("ALLOWED_ORIGINS", "http://localhost:5173"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}

	if cfg.AppEnv == "production" {
		if len(cfg.JWTSecret) < 32 {
			return cfg, fmt.Errorf("JWT_SECRET de al menos 32 caracteres es obligatorio en producción")
		}
		if os.Getenv("DATABASE_URL") == "" {
			return cfg, fmt.Errorf("DATABASE_URL explícito es obligatorio en producción")
		}
		return cfg, nil
	}

	if cfg.JWTSecret == "" {
		log.Println("AVISO: JWT_SECRET no está definido; usando un secreto de desarrollo inseguro.")
		cfg.JWTSecret = "dev-secret-change-me"
	}

	return cfg, nil
}
