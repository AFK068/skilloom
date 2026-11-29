-- +goose Up
CREATE SCHEMA IF NOT EXISTS history;
CREATE SCHEMA IF NOT EXISTS history_read;

-- +goose Down
DROP SCHEMA IF EXISTS history_read;
DROP SCHEMA IF EXISTS history;
