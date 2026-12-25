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

-- name: BackupCards :many
SELECT c.* FROM cards c
JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
WHERE d.user_id=$1 AND (sqlc.arg(deck)::text='' OR d.public_id=sqlc.arg(deck))
ORDER BY c.note_id, c.template, c.id;

-- name: BackupReviews :many
SELECT l.* FROM review_logs l
JOIN cards c ON c.id=l.card_id JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
WHERE d.user_id=$1 AND (sqlc.arg(deck)::text='' OR d.public_id=sqlc.arg(deck))
ORDER BY l.card_id, l.reviewed_at, l.id;

-- name: RestoreReview :exec
INSERT INTO review_logs(card_id, rating, interval_days, ease_factor, reviewed_at)
VALUES ($1,$2,$3,$4,$5);

-- name: SuspendRestoredNote :exec
UPDATE notes SET suspended=true WHERE id=$1;
