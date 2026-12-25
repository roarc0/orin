-- name: GetUserBySubject :one
SELECT * FROM users WHERE external_subject = $1 LIMIT 1;

-- name: GetUserByPublicID :one
SELECT * FROM users WHERE public_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (public_id, external_subject, email, display_name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (external_subject) DO UPDATE SET external_subject = EXCLUDED.external_subject
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET email = $2, display_name = $3, updated_at = NOW()
WHERE id = $1 RETURNING *;

-- name: SaveTheme :execrows
UPDATE users SET theme = $2, primary_color = $3, secondary_color = $4, updated_at = NOW() WHERE external_subject = $1;

-- name: StartSession :exec
WITH account AS (
    INSERT INTO users(public_id, external_subject, email, display_name, picture, google_refresh)
    VALUES ($1, $2, $3, $4, $6, sqlc.narg(google_refresh))
    ON CONFLICT (external_subject) DO UPDATE SET
        email = EXCLUDED.email, display_name = EXCLUDED.display_name, picture = EXCLUDED.picture,
        google_refresh = COALESCE(EXCLUDED.google_refresh, users.google_refresh), picture_checked_at = NOW(), updated_at = NOW()
    RETURNING id
)
INSERT INTO login_sessions(token_hash, user_id, expires_at)
SELECT $5, id, NOW() + INTERVAL '30 days' FROM account;

-- name: SessionUser :one
SELECT u.* FROM login_sessions s JOIN users u ON u.id=s.user_id
WHERE s.token_hash=$1 AND s.expires_at > NOW();

-- name: EndSession :exec
DELETE FROM login_sessions WHERE token_hash=$1 OR expires_at <= NOW();

-- name: ClaimPictureRefresh :one
-- Claims the daily profile refresh so concurrent requests fetch Google only once.
UPDATE users SET picture_checked_at = NOW()
WHERE external_subject = $1 AND google_refresh IS NOT NULL AND picture_checked_at < NOW() - INTERVAL '1 day'
RETURNING google_refresh;

-- name: SavePicture :exec
UPDATE users SET picture = $2, updated_at = NOW() WHERE external_subject = $1;

-- name: ForgetGoogleRefresh :exec
UPDATE users SET google_refresh = NULL WHERE external_subject = $1;

-- name: GetProgress :one
SELECT * FROM user_progress WHERE user_id = $1 AND slot = $2;

-- name: CreateProgress :one
INSERT INTO user_progress (user_id, slot, job_id, payload)
SELECT sqlc.arg(user_id)::bigint, sqlc.arg(slot)::text, NULLIF(sqlc.arg(job)::text, ''), sqlc.arg(payload)::text
WHERE sqlc.arg(job)::text = '' OR EXISTS (
    SELECT 1 FROM agent_jobs WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(job)
)
ON CONFLICT DO NOTHING RETURNING *;

-- name: UpdateProgress :one
UPDATE user_progress SET payload = sqlc.arg(payload), revision = revision + 1
WHERE user_id = sqlc.arg(user_id) AND slot = sqlc.arg(slot) AND revision = sqlc.arg(revision)
RETURNING *;
