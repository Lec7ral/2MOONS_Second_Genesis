package config

import (
	"encoding/json"
	"testing"
)

func TestLoadProductionRequiresSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATABASE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("en producción sin JWT_SECRET debería fallar")
	}

	t.Setenv("JWT_SECRET", "un-secreto-de-al-menos-32-caracteres")
	if _, err := Load(); err == nil {
		t.Fatal("en producción sin DATABASE_URL explícito debería fallar")
	}

	t.Setenv("DATABASE_URL", "postgresql://user:pass@localhost:5432/2moon_sg")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("configuración válida falló: %v", err)
	}
	if cfg.JWTSecret != "un-secreto-de-al-menos-32-caracteres" {
		t.Fatalf("JWTSecret = %q", cfg.JWTSecret)
	}
}

func TestLoadDevelopmentDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("JWT_SECRET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("en desarrollo debería cargar defaults: %v", err)
	}
	if cfg.JWTSecret == "" {
		t.Fatal("debería haber un secreto de desarrollo")
	}
}

func TestApplyPatchRejectsUnknownKeys(t *testing.T) {
	s := DefaultSettings()
	data, _ := json.Marshal(s)
	if _, err := applyPatch(s, data, map[string]json.RawMessage{"min_player_planets": json.RawMessage(`9`)}); err == nil {
		t.Fatal("applyPatch debía rechazar claves desconocidas")
	}
}
