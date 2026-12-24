-- name: RecordReview :one
WITH graded AS (
    UPDATE cards
    SET due_at = $2, interval_days = $3, ease_factor = $4,
        repetitions = $5, lapses = $6, last_reviewed_at = $7, updated_at = NOW()
    WHERE public_id = $1 AND NOT retired AND due_at <= NOW()
    RETURNING id, interval_days, ease_factor
)
INSERT INTO review_logs (card_id, rating, interval_days, ease_factor)
SELECT id, sqlc.arg(rating)::int, interval_days, ease_factor FROM graded
RETURNING id;
