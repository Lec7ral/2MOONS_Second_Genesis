-- Migración 013: capa social (chat global, amigos, tickets, récords, atajos)
-- y preferencias de cuenta (ShowChatPage, ShowBuddyListPage, ShowTicketPage,
-- ShowRecordsPage, ShowSettingsPage).

CREATE TABLE IF NOT EXISTS chat_messages (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    username VARCHAR(64) NOT NULL,
    role INT NOT NULL DEFAULT 0,
    channel INT NOT NULL DEFAULT 1,
    text TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_chat_messages_channel_created
    ON chat_messages (channel, created_at DESC);

CREATE TABLE IF NOT EXISTS buddy (
    id BIGSERIAL PRIMARY KEY,
    sender BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    owner BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    status VARCHAR(12) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sender, owner)
);
CREATE INDEX IF NOT EXISTS idx_buddy_owner ON buddy (owner);

CREATE TABLE IF NOT EXISTS tickets (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category VARCHAR(32) NOT NULL DEFAULT 'general',
    subject VARCHAR(200) NOT NULL,
    status VARCHAR(12) NOT NULL DEFAULT 'open',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_tickets_owner ON tickets (owner_id, status);

CREATE TABLE IF NOT EXISTS ticket_answers (
    id BIGSERIAL PRIMARY KEY,
    ticket_id BIGINT NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    owner_name VARCHAR(64) NOT NULL,
    message TEXT NOT NULL,
    is_staff BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_ticket_answers_ticket ON ticket_answers (ticket_id, id);

CREATE TABLE IF NOT EXISTS records (
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    element_id INT NOT NULL,
    level BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, element_id)
);

CREATE TABLE IF NOT EXISTS shortcuts (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(64) NOT NULL,
    galaxy INT NOT NULL,
    system INT NOT NULL,
    position INT NOT NULL,
    planet_type INT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_shortcuts_owner ON shortcuts (owner_id);

ALTER TABLE users ADD COLUMN IF NOT EXISTS lang VARCHAR(8) NOT NULL DEFAULT 'es';
ALTER TABLE users ADD COLUMN IF NOT EXISTS theme VARCHAR(32) NOT NULL DEFAULT 'genesis';
ALTER TABLE users ADD COLUMN IF NOT EXISTS vacation_until TIMESTAMPTZ;
ALTER TABLE users ADD COLUMN IF NOT EXISTS spy_count INT NOT NULL DEFAULT 1;
ALTER TABLE users ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'::jsonb;
