-- Migración 007: alianzas, rangos y chat.
--   psql "$DATABASE_URL" -f migrations/007_alliances.sql

CREATE TABLE IF NOT EXISTS alliances (
    id BIGSERIAL PRIMARY KEY,
    tag VARCHAR(8) NOT NULL UNIQUE,
    name VARCHAR(32) NOT NULL UNIQUE,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS alliance_ranks (
    id SMALLSERIAL PRIMARY KEY,
    alliance_id BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    name VARCHAR(32) NOT NULL,
    permissions INT NOT NULL DEFAULT 0,
    UNIQUE (alliance_id, name)
);

CREATE TABLE IF NOT EXISTS alliance_chat (
    id BIGSERIAL PRIMARY KEY,
    alliance_id BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    message VARCHAR(500) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_alliance ON users(alliance_id);
CREATE INDEX IF NOT EXISTS idx_alliance_chat ON alliance_chat(alliance_id, id DESC);
