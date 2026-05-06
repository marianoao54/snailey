-- name: GetAdminByID :one
SELECT * FROM admins
WHERE id = $1 AND is_active = true;

-- name: GetAdminByEmail :one
SELECT * FROM admins
WHERE email = $1 AND is_active = true;

-- name: CreateAdmin :one
INSERT INTO admins (
    id, email, password_hash, name, role
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;
