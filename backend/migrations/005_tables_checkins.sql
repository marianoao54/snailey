-- +goose Up
CREATE TABLE tables (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    qr_token TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE checkins (
    id UUID PRIMARY KEY,
    customer_id UUID NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    table_id UUID NOT NULL REFERENCES tables(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_checkins_customer_id ON checkins(customer_id);
CREATE INDEX idx_checkins_table_id ON checkins(table_id);

-- +goose Down
DROP TABLE checkins;
DROP TABLE tables;
