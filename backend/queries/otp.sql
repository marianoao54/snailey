-- name: CreateOTP :one
INSERT INTO otp_codes (
    id, phone, code_hash, purpose, expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: GetLatestOTP :one
SELECT * FROM otp_codes
WHERE phone = $1 AND purpose = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: IncrementOTPAttempts :exec
UPDATE otp_codes
SET attempts = attempts + 1
WHERE id = $1;

-- name: ConsumeOTP :exec
UPDATE otp_codes
SET consumed_at = now()
WHERE id = $1;

-- name: CountRecentOTPs :one
SELECT count(*) FROM otp_codes
WHERE phone = $1 AND created_at > $2;
