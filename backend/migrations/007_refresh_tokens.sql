-- +goose Up
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY,
    token_hash TEXT NOT NULL UNIQUE,
    customer_id UUID REFERENCES customers(id) ON DELETE CASCADE,
    admin_id UUID REFERENCES admins(id) ON DELETE CASCADE,
    issued_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    rotated_to_id UUID REFERENCES refresh_tokens(id),
    user_agent TEXT,
    ip_address TEXT,
    CONSTRAINT exactly_one_subject CHECK (
        (customer_id IS NOT NULL AND admin_id IS NULL) OR
        (customer_id IS NULL AND admin_id IS NOT NULL)
    )
);

CREATE INDEX idx_refresh_tokens_hash ON refresh_tokens(token_hash) WHERE revoked_at IS NULL;
CREATE INDEX idx_refresh_tokens_customer ON refresh_tokens(customer_id) WHERE revoked_at IS NULL;
CREATE INDEX idx_refresh_tokens_admin ON refresh_tokens(admin_id) WHERE revoked_at IS NULL;

-- +goose Down
DROP TABLE IF EXISTS refresh_tokens;
