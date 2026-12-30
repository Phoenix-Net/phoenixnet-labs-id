-- +goose Up
CREATE TABLE client_categories (
    id UUID NOT NULL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    name TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL DEFAULT 0
);
ALTER TABLE clients ADD COLUMN category_id UUID REFERENCES client_categories (id) ON DELETE SET NULL;
CREATE INDEX idx_clients_category_id ON clients (category_id);

-- +goose Down
DROP INDEX idx_clients_category_id;
ALTER TABLE clients DROP COLUMN category_id;
DROP TABLE client_categories;
