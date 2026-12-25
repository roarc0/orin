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
    INSERT INTO users(public_id, external_subject, email, display_name, picture)
    VALUES ($1, $2, $3, $4, $6)
    ON CONFLICT (external_subject) DO UPDATE SET
        email = EXCLUDED.email, display_name = EXCLUDED.display_name, picture = EXCLUDED.picture, updated_at = NOW()
    RETURNING id
)
INSERT INTO login_sessions(token_hash, user_id, expires_at)
SELECT $5, id, NOW() + INTERVAL '30 days' FROM account;

-- name: SessionUser :one
SELECT u.* FROM login_sessions s JOIN users u ON u.id=s.user_id
WHERE s.token_hash=$1 AND s.expires_at > NOW();

-- name: EndSession :exec
DELETE FROM login_sessions WHERE token_hash=$1 OR expires_at <= NOW();
