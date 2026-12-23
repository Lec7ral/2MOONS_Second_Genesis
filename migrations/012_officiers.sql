-- Migración 012: oficiales y bonos de comandante.
--   psql "$DATABASE_URL" -f migrations/012_officiers.sql

ALTER TABLE users ADD COLUMN IF NOT EXISTS officers JSONB NOT NULL DEFAULT '{}';
