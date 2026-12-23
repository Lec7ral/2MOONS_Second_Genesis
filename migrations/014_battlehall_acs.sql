-- Salón de batalla, grupos ACS, modo vacaciones/PC y cronjobs (migración 014).
ALTER TABLE users ADD COLUMN IF NOT EXISTS command_points DOUBLE PRECISION NOT NULL DEFAULT 30;
ALTER TABLE users ADD COLUMN IF NOT EXISTS inactive_mail BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS ref_id BIGINT NULL REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE users ADD COLUMN IF NOT EXISTS ref_bonus INT NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS banned_at TIMESTAMPTZ NULL;

ALTER TABLE fleets ADD COLUMN IF NOT EXISTS fleet_group BIGINT NULL;

CREATE TABLE IF NOT EXISTS fleet_groups (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    target_galaxy SMALLINT NOT NULL,
    target_system SMALLINT NOT NULL,
    target_position SMALLINT NOT NULL,
    target_planet_type SMALLINT NOT NULL DEFAULT 1,
    arrival_at TIMESTAMPTZ NOT NULL,
    created_by BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_fleet_groups_arrival ON fleet_groups(arrival_at);

CREATE TABLE IF NOT EXISTS fleet_group_members (
    group_id BIGINT NOT NULL REFERENCES fleet_groups(id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (group_id, user_id)
);

CREATE TABLE IF NOT EXISTS cron_runs (
    name VARCHAR(32) PRIMARY KEY,
    last_run TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS battle_hall (
    id BIGSERIAL PRIMARY KEY,
    attacker_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    attacker_name VARCHAR(64) NOT NULL,
    defender_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    defender_name VARCHAR(64) NOT NULL,
    target_planet_id BIGINT NULL,
    units DOUBLE PRECISION NOT NULL DEFAULT 0,
    result VARCHAR(1) NOT NULL DEFAULT 'w',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_battle_hall_units ON battle_hall(units DESC);
CREATE INDEX IF NOT EXISTS idx_battle_hall_created ON battle_hall(created_at DESC);
