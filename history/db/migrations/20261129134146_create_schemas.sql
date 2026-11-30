-- +goose Up
CREATE SCHEMA IF NOT EXISTS history;

-- +goose Down
DROP SCHEMA IF EXISTS history;
