-- Diplomacia de alianzas del original (tabla diplo).
CREATE TABLE IF NOT EXISTS alliance_diplomacy (
    id BIGSERIAL PRIMARY KEY,
    owner_1 BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    owner_2 BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    level SMALLINT NOT NULL CHECK (level BETWEEN 1 AND 6),
    accept BOOLEAN NOT NULL DEFAULT FALSE,
    accept_text TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (owner_1 <> owner_2)
);
CREATE INDEX IF NOT EXISTS idx_alliance_diplomacy_pair ON alliance_diplomacy (owner_1, owner_2, accept);
