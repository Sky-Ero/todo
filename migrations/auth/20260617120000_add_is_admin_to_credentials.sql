-- +goose Up
ALTER TABLE credentials ADD COLUMN is_admin BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE credentials DROP COLUMN is_admin;
