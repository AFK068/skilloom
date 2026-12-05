INSERT INTO messages (
    event_id,
    session_id,
    role,
    text,
    captured_at
)
SELECT
    event_id,
    session_id,
    role,
    text,
    captured_at
FROM UNNEST(
    $1::uuid[],
    $2::uuid[],
    $3::text[],
    $4::text[],
    $5::timestamptz[]
) AS t(event_id, session_id, role, text, captured_at)
ON CONFLICT (event_id) DO NOTHING;
