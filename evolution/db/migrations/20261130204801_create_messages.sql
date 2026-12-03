-- +goose Up
CREATE TABLE evolution.messages (
    event_id    uuid        PRIMARY KEY,
    session_id  uuid        NOT NULL,
    role        text        NOT NULL,
    text        text        NOT NULL,
    meta        jsonb,
    captured_at timestamptz NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_messages_session_order
    ON evolution.messages (session_id, captured_at, created_at);

-- +goose Down
DROP TABLE IF EXISTS evolution.messages;
