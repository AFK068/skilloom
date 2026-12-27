-- +goose Up
CREATE TABLE session_checkpoints (
    session_id      uuid        PRIMARY KEY,
    processed_until timestamptz NOT NULL,
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS session_checkpoints;
