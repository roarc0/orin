-- name: GetUserBySubject :one
SELECT * FROM users WHERE external_subject = $1 LIMIT 1;

-- name: GetUserByPublicID :one
SELECT * FROM users WHERE public_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (public_id, external_subject, email, display_name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET email = $2, display_name = $3, updated_at = NOW()
WHERE id = $1 RETURNING *;
