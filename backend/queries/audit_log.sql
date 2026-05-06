-- name: CreateAuditLog :one
INSERT INTO audit_log (
    id, admin_id, action, entity_type, entity_id, before_json, after_json
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING *;
