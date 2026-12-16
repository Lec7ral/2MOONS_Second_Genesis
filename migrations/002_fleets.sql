-- Migración 002: flotas y almacenamiento de naves/defensas.
--   psql "$DATABASE_URL" -f migrations/002_fleets.sql

ALTER TABLE planets ADD COLUMN IF NOT EXISTS ships JSONB NOT NULL DEFAULT '{}';
ALTER TABLE planets ADD COLUMN IF NOT EXISTS defenses JSONB NOT NULL DEFAULT '{}';

CREATE TABLE IF NOT EXISTS fleets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    start_planet_id BIGINT NOT NULL REFERENCES planets(id) ON DELETE CASCADE,
    target_galaxy SMALLINT NOT NULL,
    target_system SMALLINT NOT NULL,
    target_position SMALLINT NOT NULL,
    mission SMALLINT NOT NULL,
    ships JSONB NOT NULL DEFAULT '{}',
    metal DOUBLE PRECISION NOT NULL DEFAULT 0,
    crystal DOUBLE PRECISION NOT NULL DEFAULT 0,
    deuterium DOUBLE PRECISION NOT NULL DEFAULT 0,
    departure_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    arrival_at TIMESTAMPTZ NOT NULL,
    return_at TIMESTAMPTZ NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'outbound'
);

CREATE INDEX IF NOT EXISTS idx_fleets_user ON fleets(user_id);
CREATE INDEX IF NOT EXISTS idx_fleets_status ON fleets(status);
