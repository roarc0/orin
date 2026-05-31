-- name: CreateTransferJob :one
INSERT INTO transfer_jobs (public_id, user_id, direction, format, scope, scope_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetTransferJobByPublicID :one
SELECT * FROM transfer_jobs WHERE public_id = $1 AND user_id = $2 LIMIT 1;

-- name: UpdateTransferJobStatus :one
UPDATE transfer_jobs
SET status = $2, artifact_url = $3, error = $4, updated_at = NOW()
WHERE public_id = $1
RETURNING *;
