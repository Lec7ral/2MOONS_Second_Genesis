-- Migración 008: falange y puerta de salto.
--   psql "$DATABASE_URL" -f migrations/008_moonops.sql

ALTER TABLE planets ADD COLUMN IF NOT EXISTS last_jump_time TIMESTAMPTZ NULL;
