-- +goose Up
CREATE TABLE telegram_links (
    user_id   UUID        PRIMARY KEY,
    chat_id   BIGINT      NOT NULL,
    linked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS telegram_links;
