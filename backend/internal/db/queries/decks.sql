-- name: ListDecks :many
SELECT d.*,
    COUNT(c.id)::INT AS card_count,
    COUNT(c.id) FILTER (WHERE c.due_at <= NOW() AND NOT n.suspended)::INT AS due_count,
    COUNT(c.id) FILTER (WHERE n.suspended)::INT AS suspended_count
FROM decks d
LEFT JOIN notes n ON n.deck_id = d.id AND NOT n.trashed
LEFT JOIN cards c ON c.note_id = n.id AND NOT c.retired
WHERE d.user_id = $1
GROUP BY d.id
ORDER BY d.created_at DESC;

-- name: CreateDeck :one
INSERT INTO decks (public_id, user_id, name, description, color, icon)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetDeckByPublicID :one
SELECT d.*,
    COUNT(c.id)::INT AS card_count,
    COUNT(c.id) FILTER (WHERE c.due_at <= NOW() AND NOT n.suspended)::INT AS due_count,
    COUNT(c.id) FILTER (WHERE n.suspended)::INT AS suspended_count
FROM decks d
LEFT JOIN notes n ON n.deck_id = d.id AND NOT n.trashed
LEFT JOIN cards c ON c.note_id = n.id AND NOT c.retired
WHERE d.public_id = $1 AND d.user_id = $2
GROUP BY d.id;

-- name: UpdateDeck :one
UPDATE decks SET name = $3, description = $4,
    color = COALESCE(sqlc.narg(color), color),
    icon = COALESCE(sqlc.narg(icon), icon),
    updated_at = NOW()
WHERE public_id = $1 AND user_id = $2 RETURNING *;

-- name: DeleteDeck :exec
DELETE FROM decks WHERE public_id = $1 AND user_id = $2;
