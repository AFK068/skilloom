INSERT INTO sessions (
    space_id,
    user_id,
    harness,
    external_session_id
)
SELECT DISTINCT
    space_id,
    user_id,
    harness,
    external_session_id
FROM UNNEST(
    $1::uuid[],
    $2::uuid[],
    $3::text[],
    $4::text[]
) AS t(space_id, user_id, harness, external_session_id)
ORDER BY space_id, user_id, harness, external_session_id
ON CONFLICT (space_id, user_id, harness, external_session_id)
DO UPDATE SET
    last_ingested_at = now()
RETURNING id, space_id, user_id, harness, external_session_id, last_ingested_at, created_at;
