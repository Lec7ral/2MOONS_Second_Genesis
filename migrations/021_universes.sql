-- Registro de universos (Universe.class.php / config.uni del original).
CREATE TABLE IF NOT EXISTS universes (
    id SMALLINT PRIMARY KEY,
    name VARCHAR(32) NOT NULL,
    db_url TEXT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
