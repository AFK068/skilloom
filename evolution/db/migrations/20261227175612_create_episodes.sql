-- +goose Up
CREATE TABLE episodes (
    id                   uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    space_id             uuid        NOT NULL,
    session_id           uuid        NOT NULL,
    status               text        NOT NULL DEFAULT 'extracted'
        CHECK (status IN ('extracted', 'synthesized', 'skipped')),
    data                 jsonb       NOT NULL,
    evidence_message_ids uuid[]      NOT NULL DEFAULT '{}',
    search_text          text        NOT NULL,
    embedding            vector(1536),
    created_at           timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_episodes_space_status
    ON episodes (space_id, status, created_at);

CREATE INDEX idx_episodes_embedding
    ON episodes USING hnsw (embedding vector_cosine_ops);

CREATE INDEX idx_episodes_bm25
    ON episodes USING bm25 (id, space_id, (status::pdb.literal), created_at, search_text)
    WITH (key_field = 'id');

-- +goose Down
DROP TABLE IF EXISTS episodes;
