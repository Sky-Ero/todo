-- +goose Up
ALTER TABLE users RENAME TO credentials;

-- +goose Down
ALTER TABLE credentials RENAME TO users;
