INSERT INTO evolution.messages (
    event_id,
    session_id,
    role,
    text,
    meta,
    captured_at
)
SELECT
    event_id,
    session_id,
    role,
    text,
    meta,
    captured_at
FROM UNNEST(
    $1::uuid[],
    $2::uuid[],
    $3::text[],
    $4::text[],
    $5::jsonb[],
    $6::timestamptz[]
) AS t(event_id, session_id, role, text, meta, captured_at)
ON CONFLICT (event_id) DO NOTHING;
