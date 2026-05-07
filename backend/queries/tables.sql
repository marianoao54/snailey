-- name: CreateTable :one
INSERT INTO tables (
    id, name, zone, qr_token
) VALUES (
    $1, $2, $3, $4
) RETURNING *;

-- name: GetTableByToken :one
SELECT * FROM tables WHERE qr_token = $1 LIMIT 1;

-- name: GetTableByID :one
SELECT * FROM tables WHERE id = $1 LIMIT 1;

-- name: ListTables :many
SELECT * FROM tables ORDER BY zone ASC, name ASC;

-- name: UpdateTable :one
UPDATE tables
SET name = $2, zone = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteTable :exec
DELETE FROM tables WHERE id = $1;

-- name: UpsertTableByName :exec
INSERT INTO tables (id, name, zone, qr_token)
VALUES ($1, $2, $3, $4)
ON CONFLICT (name) DO UPDATE SET zone = EXCLUDED.zone;

