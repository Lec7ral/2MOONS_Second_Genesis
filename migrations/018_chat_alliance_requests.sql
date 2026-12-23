-- Chat del original: banned/invitations/online (AJAXChat) y solicitudes de alianza.
CREATE TABLE IF NOT EXISTS chat_bans (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    user_name VARCHAR(64) NOT NULL,
    date_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS chat_invitations (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    channel INT NOT NULL,
    date_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, channel)
);

CREATE TABLE IF NOT EXISTS chat_online (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    user_name VARCHAR(64) NOT NULL,
    role SMALLINT NOT NULL DEFAULT 0,
    channel INT NOT NULL,
    date_time TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ip TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, channel)
);
CREATE INDEX IF NOT EXISTS idx_chat_online_channel ON chat_online (channel, date_time DESC);

ALTER TABLE alliances ADD COLUMN IF NOT EXISTS ally_request TEXT NOT NULL DEFAULT '';
ALTER TABLE alliances ADD COLUMN IF NOT EXISTS ally_request_notallow BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE alliances ADD COLUMN IF NOT EXISTS ally_request_min_points BIGINT NOT NULL DEFAULT 0;
ALTER TABLE alliances ADD COLUMN IF NOT EXISTS ally_max_members INT NOT NULL DEFAULT 20;

CREATE TABLE IF NOT EXISTS alliance_request (
    id BIGSERIAL PRIMARY KEY,
    text TEXT NOT NULL DEFAULT '',
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    alliance_id BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (alliance_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_alliance_request_ally ON alliance_request (alliance_id, created_at);
