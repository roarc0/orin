-- name: CreateReviewLog :one
INSERT INTO review_logs (card_id, rating, interval_days, ease_factor)
VALUES ($1, $2, $3, $4)
RETURNING *;
