-- +goose Up
ALTER TABLE tasks ADD COLUMN deadline_notified boolean DEFAULT FALSE;

-- +goose Down
ALTER TABLE tasks DROP COLUMN deadline_notified;
