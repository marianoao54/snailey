-- +goose Up
CREATE TABLE tiers (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    points_required BIGINT NOT NULL,
    sort_order INT NOT NULL,
    image_url TEXT,
    description TEXT,
    benefits_json JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE transactions (
    id UUID PRIMARY KEY,
    customer_id UUID REFERENCES customers(id) NOT NULL,
    amount_cents BIGINT NOT NULL,
    points_earned BIGINT NOT NULL,
    source TEXT NOT NULL,
    reference_external_id TEXT,
    notes TEXT,
    created_by_admin_id UUID REFERENCES admins(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_transactions_customer_id ON transactions(customer_id);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value_json JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by_admin_id UUID REFERENCES admins(id)
);

CREATE TABLE audit_log (
    id UUID PRIMARY KEY,
    admin_id UUID REFERENCES admins(id),
    action TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id UUID NOT NULL,
    before_json JSONB,
    after_json JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE customers ADD COLUMN tier_id UUID REFERENCES tiers(id);

-- +goose Down
ALTER TABLE customers DROP COLUMN tier_id;
DROP TABLE audit_log;
DROP TABLE settings;
DROP TABLE transactions;
DROP TABLE tiers;
