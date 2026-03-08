-- +goose Up

-- Таблица пользователей
CREATE TABLE users (
    id          BIGSERIAL PRIMARY KEY,
    telegram_id BIGINT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_users_telegram_id ON users (telegram_id);

-- +goose Down

DROP INDEX IF EXISTS idx_users_telegram_id;
DROP TABLE IF EXISTS users;
