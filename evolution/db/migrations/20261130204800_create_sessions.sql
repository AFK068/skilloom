-- +goose Up
CREATE TABLE evolution.sessions (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id            uuid        NOT NULL,
    user_id             uuid        NOT NULL,
    harness             text        NOT NULL,
    external_session_id text        NOT NULL,
    first_message_at    timestamptz NOT NULL,
    last_message_at     timestamptz NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),

    UNIQUE (space_id, user_id, harness, external_session_id)
);

CREATE INDEX idx_sessions_space_last_message
    ON evolution.sessions (space_id, last_message_at DESC);

-- +goose Down
DROP TABLE IF EXISTS evolution.sessions;
