-- name: CreateCard :one
INSERT INTO cards (public_id, note_id, template, due_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCardsByNoteID :many
SELECT * FROM cards WHERE note_id = $1 ORDER BY template;

-- name: DeleteCardsByNoteID :exec
DELETE FROM cards WHERE note_id = $1;

-- name: GetDueCards :many
SELECT c.public_id, c.template, c.due_at, c.interval_days, c.ease_factor,
       c.repetitions, c.lapses, c.last_reviewed_at,
       n.fields, n.public_id AS note_public_id,
       ct.name AS card_type_name,
       d.public_id AS deck_public_id
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE d.public_id = $1
  AND d.user_id = $2
  AND c.due_at <= NOW()
ORDER BY c.due_at ASC
LIMIT $3;

-- name: GetCardByPublicID :one
SELECT c.*, d.user_id
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN decks d ON d.id = n.deck_id
WHERE c.public_id = $1 LIMIT 1;

-- name: UpdateCardSchedule :one
UPDATE cards
SET due_at = $2, interval_days = $3, ease_factor = $4,
    repetitions = $5, lapses = $6, last_reviewed_at = $7, updated_at = NOW()
WHERE public_id = $1
RETURNING *;
