-- name: ListNotesByDeck :many
SELECT n.*, ct.name AS card_type_name, d.public_id AS deck_public_id, n.xmin::text AS revision,
    (SELECT coalesce(max(c.lapses),0)::int FROM cards c WHERE c.note_id=n.id AND NOT c.retired) AS lapses,
    coalesce((SELECT c.public_id FROM cards c WHERE c.note_id=n.id AND NOT c.retired ORDER BY c.lapses DESC, c.id LIMIT 1),'')::text AS hardest_card_id,
    (SELECT count(*)::int FROM cards c JOIN review_logs l ON l.card_id=c.id WHERE c.note_id=n.id) AS review_count
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id AND NOT d.in_trash
WHERE NOT n.trashed AND d.user_id = sqlc.arg(user_id)
  AND (d.public_id = sqlc.arg(public_id)
       OR (sqlc.arg(public_id)::text = '' AND sqlc.arg(flagged_only)::boolean))
  AND (NOT sqlc.arg(flagged_only)::boolean OR n.flagged)
ORDER BY n.created_at DESC;

-- name: CreateNote :one
INSERT INTO notes (public_id, deck_id, card_type_id, fields)
VALUES (
    $1,
    (SELECT id FROM decks WHERE NOT decks.in_trash AND decks.public_id = $2 AND decks.user_id = $3),
    (SELECT id FROM card_types WHERE card_types.public_id = $4),
    $5
) RETURNING *;

-- name: GetNoteByPublicID :one
SELECT n.*, ct.name AS card_type_name, d.public_id AS deck_public_id, n.xmin::text AS revision
FROM notes n
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id AND NOT d.in_trash
WHERE n.public_id = $1 AND d.user_id = $2 AND NOT n.trashed
LIMIT 1 FOR UPDATE OF n;

-- name: UpdateNote :one
UPDATE notes SET fields = $2, flagged = FALSE, updated_at = NOW()
WHERE public_id = $1 AND NOT trashed
RETURNING *;

-- name: ResumePausedNote :exec
-- Return a note set aside after repeated misses to the queue once it has been dealt with.
UPDATE notes n SET suspended = FALSE, flagged = FALSE
FROM decks d
WHERE d.id = n.deck_id AND d.user_id = sqlc.arg(user_id) AND n.public_id = sqlc.arg(public_id)
  AND n.suspended AND n.flagged
  AND EXISTS (SELECT 1 FROM cards c WHERE c.note_id = n.id AND NOT c.retired AND c.lapses >= 8);

-- name: SetNoteFlag :one
UPDATE notes SET flagged = $2
WHERE notes.public_id = $1 AND NOT notes.trashed AND notes.deck_id IN (
    SELECT id FROM decks WHERE NOT decks.in_trash AND decks.user_id = $3
)
RETURNING public_id;

-- name: DeleteNote :exec
DELETE FROM notes
WHERE notes.public_id = $1 AND NOT notes.trashed AND notes.deck_id IN (
    SELECT id FROM decks WHERE NOT decks.in_trash AND decks.user_id = $2
);
