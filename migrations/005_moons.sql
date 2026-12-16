-- Migración 005: las lunas comparten coordenadas con su planeta.
--   psql "$DATABASE_URL" -f migrations/005_moons.sql

ALTER TABLE planets DROP CONSTRAINT IF EXISTS planets_galaxy_system_position_key;
ALTER TABLE planets ADD CONSTRAINT planets_coords_type_key UNIQUE (galaxy, system, position, planet_type);
