-- Migración 009: salud del worker de eventos, duración de regreso e índice de falange.
--   psql "$DATABASE_URL" -f migrations/009_event_health.sql

ALTER TABLE events ADD COLUMN IF NOT EXISTS attempts SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE events ADD COLUMN IF NOT EXISTS last_error TEXT NULL;

ALTER TABLE fleets ADD COLUMN IF NOT EXISTS return_duration DOUBLE PRECISION NULL;

CREATE INDEX IF NOT EXISTS idx_fleets_target_coords ON fleets(target_galaxy, target_system, status);
