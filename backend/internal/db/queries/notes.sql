-- name: ListNotesByDeck :many
SELECT n.*, ct.name AS card_type_name
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE d.public_id = $1 AND d.user_id = $2
ORDER BY n.created_at DESC;

-- name: CreateNote :one
INSERT INTO notes (public_id, deck_id, card_type_id, fields)
VALUES (
    $1,
    (SELECT id FROM decks WHERE decks.public_id = $2 AND decks.user_id = $3),
    (SELECT id FROM card_types WHERE card_types.public_id = $4),
    $5
) RETURNING *;

-- name: GetNoteByPublicID :one
SELECT n.*, ct.name AS card_type_name
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id
WHERE n.public_id = $1 AND d.user_id = $2
LIMIT 1;

-- name: UpdateNote :one
UPDATE notes SET fields = $2, updated_at = NOW()
WHERE public_id = $1
RETURNING *;

-- name: DeleteNote :exec
DELETE FROM notes
WHERE notes.public_id = $1 AND notes.deck_id IN (
    SELECT id FROM decks WHERE decks.user_id = $2
);
