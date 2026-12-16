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
    deuterium_proc_tech SMALLINT NOT NULL DEFAULT 0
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
    UNIQUE (galaxy, system, position, planet_type)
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
    return_at TIMESTAMPTZ NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'outbound' -- outbound | returning | done
);

CREATE INDEX IF NOT EXISTS idx_fleets_user ON fleets(user_id);
CREATE INDEX IF NOT EXISTS idx_fleets_status ON fleets(status);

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
