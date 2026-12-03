-- +goose Up
CREATE SCHEMA IF NOT EXISTS evolution;

-- +goose Down
DROP SCHEMA IF EXISTS evolution;
