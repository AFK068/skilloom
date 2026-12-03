INSERT INTO evolution.sessions (
    space_id,
    user_id,
    harness,
    external_session_id,
    first_message_at,
    last_message_at
)
SELECT
    space_id,
    user_id,
    harness,
    external_session_id,
    MIN(first_message_at),
    MAX(last_message_at)
FROM UNNEST(
    $1::uuid[],
    $2::uuid[],
    $3::text[],
    $4::text[],
    $5::timestamptz[],
    $6::timestamptz[]
) AS t(space_id, user_id, harness, external_session_id, first_message_at, last_message_at)
GROUP BY space_id, user_id, harness, external_session_id
ORDER BY space_id, user_id, harness, external_session_id
ON CONFLICT (space_id, user_id, harness, external_session_id)
DO UPDATE SET
    first_message_at = LEAST(evolution.sessions.first_message_at, EXCLUDED.first_message_at),
    last_message_at  = GREATEST(evolution.sessions.last_message_at, EXCLUDED.last_message_at)
RETURNING id, space_id, user_id, harness, external_session_id, first_message_at, last_message_at, created_at;
