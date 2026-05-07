-- name: GetSetting :one
SELECT * FROM settings
WHERE key = $1;

-- name: GetAllSettings :many
SELECT * FROM settings
ORDER BY key ASC;

-- name: UpsertSetting :one
INSERT INTO settings (key, value_json, updated_by_admin_id)
VALUES ($1, $2, $3)
ON CONFLICT (key) DO UPDATE
SET value_json = EXCLUDED.value_json,
    updated_by_admin_id = EXCLUDED.updated_by_admin_id,
    updated_at = now()
RETURNING *;

-- name: SeedSetting :exec
INSERT INTO settings (key, value_json)
VALUES ($1, $2)
ON CONFLICT (key) DO NOTHING;
