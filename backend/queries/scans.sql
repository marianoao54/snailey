-- name: CreateBenefitClaim :one
INSERT INTO benefit_claims (
    id, customer_id, benefit_type, reference_id, scanned_by_admin_id
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetBenefitClaimsByCustomer :many
SELECT * FROM benefit_claims
WHERE customer_id = $1
ORDER BY created_at DESC;

-- name: GetBenefitClaimsByAdmin :many
SELECT * FROM benefit_claims
WHERE scanned_by_admin_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
