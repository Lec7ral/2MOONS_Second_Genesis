-- Migración 010: consola de administración y configuración en vivo.
--   psql "$DATABASE_URL" -f migrations/010_admin_console.sql

CREATE TABLE IF NOT EXISTS server_config (
    key VARCHAR(48) PRIMARY KEY,
    value JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS banned BOOLEAN NOT NULL DEFAULT FALSE;
