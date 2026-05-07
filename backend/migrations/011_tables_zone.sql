-- +goose Up
ALTER TABLE tables ADD COLUMN IF NOT EXISTS zone TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_tables_name_unique ON tables(name);

-- +goose Down
DROP INDEX IF EXISTS idx_tables_name_unique;
ALTER TABLE tables DROP COLUMN IF EXISTS zone;
