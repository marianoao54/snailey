-- +goose Up
CREATE TABLE events (
    id UUID PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    date TIMESTAMPTZ NOT NULL,
    image_url TEXT,
    required_tier_id UUID REFERENCES tiers(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE benefit_claims (
    id UUID PRIMARY KEY,
    customer_id UUID REFERENCES customers(id) NOT NULL,
    benefit_type TEXT NOT NULL,
    reference_id UUID,
    scanned_by_admin_id UUID REFERENCES admins(id) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_benefit_claims_customer_id ON benefit_claims(customer_id);

-- +goose Down
DROP TABLE benefit_claims;
DROP TABLE events;
