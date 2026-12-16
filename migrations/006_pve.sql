-- Migración 006: PVE "El Frente Fronterizo".
--   psql "$DATABASE_URL" -f migrations/006_pve.sql

ALTER TABLE users ADD COLUMN IF NOT EXISTS alloys DOUBLE PRECISION NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS pve_targets (
    planet_id BIGINT PRIMARY KEY REFERENCES planets(id) ON DELETE CASCADE,
    difficulty SMALLINT NOT NULL,
    respawn_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
