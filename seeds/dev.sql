-- Dev seed: creates a default company so Register works out of the box.
-- Run manually after `goose up`:
--   psql -U postgres -d task_manager -f seeds/dev.sql
-- NOT part of migrations. Safe to run multiple times.

INSERT INTO companies (name)
SELECT 'Default Company'
WHERE NOT EXISTS (SELECT 1 FROM companies WHERE name = 'Default Company');