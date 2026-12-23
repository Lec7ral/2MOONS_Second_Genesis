-- GDD: talentos de oficiales, Cuenta Commander, cosméticos y Sector Cero.
ALTER TABLE users ADD COLUMN IF NOT EXISTS talent_faction VARCHAR(20) NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS talent_active_until TIMESTAMPTZ NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS talent_cooldown_until TIMESTAMPTZ NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS commander_until TIMESTAMPTZ NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS cosmetic_skin VARCHAR(32) NOT NULL DEFAULT 'default';
ALTER TABLE users ADD COLUMN IF NOT EXISTS medals JSONB NOT NULL DEFAULT '[]';

CREATE TABLE IF NOT EXISTS sector_zero (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    alliance_id BIGINT NULL REFERENCES alliances(id) ON DELETE SET NULL,
    resources BIGINT NOT NULL DEFAULT 0,
    target_resources BIGINT NOT NULL DEFAULT 1000000000,
    status VARCHAR(16) NOT NULL DEFAULT 'building',
    siege_ends_at TIMESTAMPTZ NULL,
    winner_alliance_id BIGINT NULL REFERENCES alliances(id) ON DELETE SET NULL,
    attacks_repelled INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ NULL
);

INSERT INTO sector_zero (id) VALUES (1) ON CONFLICT (id) DO NOTHING;
