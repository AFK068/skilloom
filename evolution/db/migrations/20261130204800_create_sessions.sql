-- +goose Up
CREATE TABLE sessions (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id            uuid        NOT NULL,
    user_id             uuid        NOT NULL,
    harness             text        NOT NULL,
    external_session_id text        NOT NULL,
    last_ingested_at    timestamptz NOT NULL DEFAULT now(),
    created_at          timestamptz NOT NULL DEFAULT now(),

    UNIQUE (space_id, user_id, harness, external_session_id)
);

CREATE INDEX idx_sessions_last_ingested
    ON sessions (last_ingested_at);

-- +goose Down
DROP TABLE IF EXISTS sessions;
