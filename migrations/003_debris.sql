-- Migración 003: campo de escombros por planeta.
--   psql "$DATABASE_URL" -f migrations/003_debris.sql

ALTER TABLE planets ADD COLUMN IF NOT EXISTS debris_metal DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE planets ADD COLUMN IF NOT EXISTS debris_crystal DOUBLE PRECISION NOT NULL DEFAULT 0;
