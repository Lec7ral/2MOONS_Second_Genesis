-- Esquema inicial para la base de datos de Nova Renaissance
-- Basado en el análisis del install.sql original de 2Moons.

-- Tabla de Usuarios
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(32) NOT NULL UNIQUE,
    password_hash VARCHAR(60) NOT NULL, -- bcrypt hash
    email VARCHAR(64) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login TIMESTAMPTZ NOT NULL DEFAULT NOW(), -- onlinetime
    auth_level SMALLINT NOT NULL DEFAULT 0, -- 0=user, 1=mod, 2=admin
    main_planet_id BIGINT NULL, -- ID del planeta principal, se establecerá después de crear el planeta
    darkmatter DOUBLE PRECISION NOT NULL DEFAULT 0,
    alloys DOUBLE PRECISION NOT NULL DEFAULT 0, -- Aleaciones Extrañas del PVE
    vacation_mode BOOLEAN NOT NULL DEFAULT FALSE,
    vacation_until TIMESTAMPTZ NULL,
    research_queue TEXT NULL, -- JSON de la cola de investigación
    alliance_id BIGINT NULL, -- REFERENCES alliances(id) ON DELETE SET NULL (cuando tengamos tabla alliances)
    alliance_rank_id SMALLINT NOT NULL DEFAULT 0,

    -- Niveles de tecnologías
    spy_tech SMALLINT NOT NULL DEFAULT 0,
    computer_tech SMALLINT NOT NULL DEFAULT 0,
    military_tech SMALLINT NOT NULL DEFAULT 0,
    defence_tech SMALLINT NOT NULL DEFAULT 0,
    shield_tech SMALLINT NOT NULL DEFAULT 0,
    energy_tech SMALLINT NOT NULL DEFAULT 0,
    hyperspace_tech SMALLINT NOT NULL DEFAULT 0,
    combustion_tech SMALLINT NOT NULL DEFAULT 0,
    impulse_motor_tech SMALLINT NOT NULL DEFAULT 0,
    hyperspace_motor_tech SMALLINT NOT NULL DEFAULT 0,
    laser_tech SMALLINT NOT NULL DEFAULT 0,
    ionic_tech SMALLINT NOT NULL DEFAULT 0,
    buster_tech SMALLINT NOT NULL DEFAULT 0,
    intergalactic_tech SMALLINT NOT NULL DEFAULT 0,
    expedition_tech SMALLINT NOT NULL DEFAULT 0,
    graviton_tech SMALLINT NOT NULL DEFAULT 0,
    metal_proc_tech SMALLINT NOT NULL DEFAULT 0,
    crystal_proc_tech SMALLINT NOT NULL DEFAULT 0,
    deuterium_proc_tech SMALLINT NOT NULL DEFAULT 0,
    banned BOOLEAN NOT NULL DEFAULT FALSE,
    officers JSONB NOT NULL DEFAULT '{}'
);

-- Tabla de Planetas
CREATE TABLE IF NOT EXISTS planets (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    is_moon BOOLEAN NOT NULL DEFAULT FALSE,
    galaxy SMALLINT NOT NULL,
    system SMALLINT NOT NULL,
    position SMALLINT NOT NULL,
    planet_type SMALLINT NOT NULL DEFAULT 1, -- 1=planeta, 3=luna

    last_update TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    -- Recursos actuales
    metal DOUBLE PRECISION NOT NULL DEFAULT 0,
    crystal DOUBLE PRECISION NOT NULL DEFAULT 0,
    deuterium DOUBLE PRECISION NOT NULL DEFAULT 0,
    energy DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Tasas de producción/consumo (se pueden calcular en Go, pero el original las guarda)
    metal_perhour DOUBLE PRECISION NOT NULL DEFAULT 0,
    crystal_perhour DOUBLE PRECISION NOT NULL DEFAULT 0,
    deuterium_perhour DOUBLE PRECISION NOT NULL DEFAULT 0,
    energy_used DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Almacenamiento máximo
    metal_max DOUBLE PRECISION NOT NULL DEFAULT 100000,
    crystal_max DOUBLE PRECISION NOT NULL DEFAULT 100000,
    deuterium_max DOUBLE PRECISION NOT NULL DEFAULT 100000,

    -- Propiedades físicas
    diameter INT NOT NULL DEFAULT 12800,
    field_current SMALLINT NOT NULL DEFAULT 0,
    field_max SMALLINT NOT NULL DEFAULT 163,
    temp_min SMALLINT NOT NULL DEFAULT -17,
    temp_max SMALLINT NOT NULL DEFAULT 23,

    -- Colas de construcción (JSON o similar)
    building_queue TEXT NULL, -- b_building_id
    hangar_queue TEXT NULL,   -- b_hangar_id

    -- Naves y defensas actuales (JSON: {"204": 10, ...})
    ships JSONB NOT NULL DEFAULT '{}',
    defenses JSONB NOT NULL DEFAULT '{}',

    -- Campo de escombros en órbita
    debris_metal DOUBLE PRECISION NOT NULL DEFAULT 0,
    debris_crystal DOUBLE PRECISION NOT NULL DEFAULT 0,

    -- Niveles de Edificios
    metal_mine SMALLINT NOT NULL DEFAULT 0,
    crystal_mine SMALLINT NOT NULL DEFAULT 0,
    deuterium_synthesizer SMALLINT NOT NULL DEFAULT 0,
    solar_plant SMALLINT NOT NULL DEFAULT 0,
    fusion_plant SMALLINT NOT NULL DEFAULT 0,
    robot_factory SMALLINT NOT NULL DEFAULT 0,
    nano_factory SMALLINT NOT NULL DEFAULT 0,
    hangar SMALLINT NOT NULL DEFAULT 0,
    metal_storage SMALLINT NOT NULL DEFAULT 0,
    crystal_storage SMALLINT NOT NULL DEFAULT 0,
    deuterium_storage SMALLINT NOT NULL DEFAULT 0,
    laboratory SMALLINT NOT NULL DEFAULT 0,
    terraformer SMALLINT NOT NULL DEFAULT 0,
    university SMALLINT NOT NULL DEFAULT 0,
    alliance_depot SMALLINT NOT NULL DEFAULT 0,
    missile_silo SMALLINT NOT NULL DEFAULT 0,

    -- Campos específicos de luna
    moon_base SMALLINT NOT NULL DEFAULT 0,
    phalanx SMALLINT NOT NULL DEFAULT 0,
    jump_gate SMALLINT NOT NULL DEFAULT 0,
    id_luna BIGINT NULL, -- ID de la luna asociada (si es un planeta), o ID del planeta si este es una luna
    last_jump_time TIMESTAMPTZ NULL, -- último uso de la puerta de salto

    -- Un planeta/luna debe tener una posición única en un sistema solar
    CONSTRAINT planets_coords_type_key UNIQUE (galaxy, system, position, planet_type)
);

-- Añadir la restricción de clave externa para main_planet_id en users
-- Esto se hace después de crear la tabla planets para evitar un error de referencia circular
ALTER TABLE users
ADD CONSTRAINT fk_main_planet
FOREIGN KEY (main_planet_id)
REFERENCES planets(id)
ON DELETE SET NULL;

-- Crear índices para acelerar búsquedas comunes
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_planets_user_id ON planets(user_id);
CREATE INDEX IF NOT EXISTS idx_planets_coords ON planets(galaxy, system, position);

-- Cola de eventos del servidor (construcciones, investigaciones, flotas...).
CREATE TABLE IF NOT EXISTS events (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    planet_id BIGINT NOT NULL REFERENCES planets(id) ON DELETE CASCADE,
    type VARCHAR(32) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}',
    due_at TIMESTAMPTZ NOT NULL,
    processed_at TIMESTAMPTZ NULL,
    attempts SMALLINT NOT NULL DEFAULT 0,
    last_error TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_events_pending ON events(due_at) WHERE processed_at IS NULL;

-- Flotas en vuelo (salida, llegada y regreso).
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
    return_duration DOUBLE PRECISION NULL,
    return_at TIMESTAMPTZ NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'outbound' -- outbound | returning | done
);

CREATE INDEX IF NOT EXISTS idx_fleets_user ON fleets(user_id);
CREATE INDEX IF NOT EXISTS idx_fleets_status ON fleets(status);
CREATE INDEX IF NOT EXISTS idx_fleets_target_coords ON fleets(target_galaxy, target_system, status);

-- Informes de espionaje y batalla.
CREATE TABLE IF NOT EXISTS reports (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(16) NOT NULL,
    planet_id BIGINT NULL REFERENCES planets(id) ON DELETE SET NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_reports_user ON reports(user_id, id DESC);

-- Objetivos Renegados del PVE ("El Frente Fronterizo").
CREATE TABLE IF NOT EXISTS pve_targets (
    planet_id BIGINT PRIMARY KEY REFERENCES planets(id) ON DELETE CASCADE,
    difficulty SMALLINT NOT NULL,
    respawn_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Alianzas, rangos y chat.
CREATE TABLE IF NOT EXISTS alliances (
    id BIGSERIAL PRIMARY KEY,
    tag VARCHAR(8) NOT NULL UNIQUE,
    name VARCHAR(32) NOT NULL UNIQUE,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    ally_request TEXT NOT NULL DEFAULT '',
    ally_request_notallow BOOLEAN NOT NULL DEFAULT FALSE,
    ally_request_min_points BIGINT NOT NULL DEFAULT 0,
    ally_max_members INT NOT NULL DEFAULT 20,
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

-- Mensajería privada y notas.
CREATE TABLE IF NOT EXISTS messages (
    id BIGSERIAL PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    subject VARCHAR(100) NOT NULL,
    body TEXT NOT NULL,
    read_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_owner ON messages(owner_id, id DESC);

CREATE TABLE IF NOT EXISTS notes (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(100) NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Configuración editable del servidor (panel de administración).
CREATE TABLE IF NOT EXISTS server_config (
    key VARCHAR(48) PRIMARY KEY,
    value JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Capa social y preferencias de cuenta (migración 013).
ALTER TABLE users ADD COLUMN IF NOT EXISTS lang VARCHAR(8) NOT NULL DEFAULT 'es';
ALTER TABLE users ADD COLUMN IF NOT EXISTS theme VARCHAR(32) NOT NULL DEFAULT 'genesis';
ALTER TABLE users ADD COLUMN IF NOT EXISTS spy_count INT NOT NULL DEFAULT 1;
ALTER TABLE users ADD COLUMN IF NOT EXISTS settings JSONB NOT NULL DEFAULT '{}'::jsonb;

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

-- Salón de batalla, grupos ACS, puntos de comando y cronjobs (migración 014).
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

-- Estado de cronjobs (Daily/InactiveMail/Referral/Statistic).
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

CREATE TABLE IF NOT EXISTS alliance_request (
    id BIGSERIAL PRIMARY KEY,
    text TEXT NOT NULL DEFAULT '',
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    alliance_id BIGINT NOT NULL REFERENCES alliances(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (alliance_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_alliance_request_ally ON alliance_request (alliance_id, created_at);

-- Suscripciones Web Push (VAPID) para alertas con la app cerrada.
CREATE TABLE IF NOT EXISTS push_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    endpoint TEXT NOT NULL,
    p256dh TEXT NOT NULL,
    auth TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, endpoint)
);
CREATE INDEX IF NOT EXISTS idx_push_subscriptions_user ON push_subscriptions (user_id);

-- Recuperación de contraseña (ShowLostPasswordPage / lostpassword del original).
CREATE TABLE IF NOT EXISTS password_resets (
    token_hash VARCHAR(64) PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_password_resets_user ON password_resets (user_id);

-- Registro de universos (Universe.class.php / config.uni del original).
CREATE TABLE IF NOT EXISTS universes (
    id SMALLINT PRIMARY KEY,
    name VARCHAR(32) NOT NULL,
    db_url TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
