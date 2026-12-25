-- name: CreateAgentJob :one
INSERT INTO agent_jobs (id, user_id, title, model, endpoint, target, total, step, work)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
RETURNING *;

-- name: ListAgentJobs :many
SELECT id, title, status, step, completed, total, model, target, created_at, deck_id, error
FROM agent_jobs WHERE user_id = $1 ORDER BY created_at DESC;

-- name: GetAgentJob :one
SELECT * FROM agent_jobs WHERE id = $1 AND user_id = $2;

-- name: CancelAgentJob :one
UPDATE agent_jobs SET status='cancelled', claim='', updated_at=NOW()
WHERE id=$1 AND user_id=$2 AND status IN ('queued','running') RETURNING *;

-- name: RetryAgentJob :one
UPDATE agent_jobs SET status='queued', error='', updated_at=NOW()
WHERE id=$1 AND user_id=$2 AND status IN ('failed','cancelled') RETURNING *;

-- name: DeleteAgentJob :execrows
DELETE FROM agent_jobs WHERE id=$1 AND user_id=$2;

-- name: ClaimAgentJob :one
UPDATE agent_jobs SET status='running', claim=$1, updated_at=NOW()
WHERE id = (SELECT id FROM agent_jobs
    WHERE status='queued' OR (status='running' AND updated_at < NOW() - INTERVAL '30 seconds')
    ORDER BY updated_at LIMIT 1 FOR UPDATE SKIP LOCKED)
RETURNING *;

-- name: HeartbeatAgentJob :execrows
UPDATE agent_jobs SET updated_at=NOW() WHERE id=$1 AND claim=$2 AND status='running';

-- name: SaveAgentStep :execrows
UPDATE agent_jobs SET status=$3, step=$4, completed=$5, error=$6, work=$7, claim='', updated_at=NOW()
WHERE id=$1 AND claim=$2 AND status='running';

-- name: LockAgentJob :one
SELECT * FROM agent_jobs WHERE id=$1 AND user_id=$2 FOR UPDATE;

-- name: PublishAgentJob :exec
UPDATE agent_jobs SET status='published', deck_id=$3, title=$4, work='{}', updated_at=NOW()
WHERE id=$1 AND user_id=$2;
