-- +goose Up
CREATE TABLE coupons (
    id UUID PRIMARY KEY,
    customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    reward_type TEXT NOT NULL, -- 'birthday', 'manual', 'tier_promo'
    qr_token TEXT UNIQUE NOT NULL,
    status TEXT NOT NULL DEFAULT 'active', -- 'active', 'redeemed', 'expired'
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_coupons_customer_id ON coupons(customer_id);
CREATE INDEX idx_coupons_qr_token ON coupons(qr_token);

-- +goose Down
DROP TABLE coupons;
