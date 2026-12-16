-- Migración 001: cimientos del core.
-- Aplica esto sobre una base de datos ya existente creada con schema.sql:
--   psql "$DATABASE_URL" -f migrations/001_core.sql
-- En una base nueva, schema.sql ya incluye todo esto.

-- Tecnologías de procesamiento de recursos (elementos 131/132/133 del 2Moons original).
ALTER TABLE users ADD COLUMN IF NOT EXISTS metal_proc_tech SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS crystal_proc_tech SMALLINT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS deuterium_proc_tech SMALLINT NOT NULL DEFAULT 0;

-- Cola de eventos del servidor (construcciones, investigaciones, flotas...).
CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    planet_id BIGINT NOT NULL REFERENCES planets(id) ON DELETE CASCADE,
    type VARCHAR(32) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}',
    due_at TIMESTAMPTZ NOT NULL,
    processed_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_pending ON events(due_at) WHERE processed_at IS NULL;
