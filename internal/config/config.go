// Package config centraliza la configuración del servidor leída de variables
// de entorno, con valores por defecto para desarrollo local.
package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contiene toda la configuración del servidor.
type Config struct {
	DatabaseURL    string
	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	JWTSecret      string
	Port           string
	FleetSpeed     float64
	GateWait       time.Duration
	AllowedOrigins []string
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// Load lee la configuración del entorno. En desarrollo, si no hay .env, usa
// valores locales por defecto.
func Load() Config {
	cfg := Config{
		DatabaseURL:   getenv("DATABASE_URL", "postgresql://postgres:ok@localhost:5432/2moon_sg"),
		RedisAddr:     getenv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		JWTSecret:     getenv("JWT_SECRET", ""),
		Port:          getenv("PORT", "8080"),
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

	if cfg.JWTSecret == "" {
		log.Println("AVISO: JWT_SECRET no está definido; usando un secreto de desarrollo inseguro.")
		cfg.JWTSecret = "dev-secret-change-me"
	}

	return cfg
}
