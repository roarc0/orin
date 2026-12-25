-- name: CreateDueCard :exec
INSERT INTO cards (public_id, note_id, template) VALUES ($1, $2, $3);

-- name: CreateCard :one
INSERT INTO cards (public_id, note_id, template, due_at, interval_days, ease_factor, repetitions, lapses, last_reviewed_at, retired)
VALUES ($1, $2, $3, $4, sqlc.arg(interval_days), sqlc.arg(ease_factor), sqlc.arg(repetitions), sqlc.arg(lapses), sqlc.arg(last_reviewed_at), sqlc.arg(retired))
RETURNING *;

-- name: GetCardsByNoteID :many
SELECT * FROM cards WHERE note_id = $1 AND NOT retired ORDER BY template;

-- name: DeleteCardsByNoteID :exec
DELETE FROM cards WHERE note_id = $1;

-- name: GetReviewCards :many
SELECT c.public_id, c.template, c.due_at, c.interval_days, c.ease_factor,
       c.repetitions, c.lapses, c.last_reviewed_at,
       n.fields, n.flagged, n.public_id AS note_public_id,
       ct.name AS card_type_name,
       d.public_id AS deck_public_id,
       (c.due_at <= NOW()) AS is_due
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN card_types ct ON ct.id = n.card_type_id
JOIN decks d ON d.id = n.deck_id AND NOT d.in_trash
LEFT JOIN coach_cards coach ON sqlc.arg(focus)::text='coach' AND coach.card_id=c.id
WHERE (d.public_id = sqlc.arg(deck_public_id)
       OR (sqlc.arg(deck_public_id)::text = '' AND NOT d.archived AND (sqlc.arg(filter)::int = 1 OR sqlc.arg(focus)::text <> '' OR sqlc.arg(selected)::text <> '')))
  AND (sqlc.arg(selected)::text = '' OR c.public_id = ANY(string_to_array(sqlc.arg(selected), ',')))
  AND (sqlc.arg(topic)::text = '' OR regexp_split_to_array(sqlc.arg(topic)::text, '\s*,\s*') && regexp_split_to_array(trim(d.topics), '\s*,\s*'))
  AND (sqlc.arg(focus)::text = '' OR coach.card_id IS NOT NULL OR (sqlc.arg(focus)='weak' AND c.lapses >= 2)
       OR (sqlc.arg(focus)='recent' AND EXISTS (SELECT 1 FROM review_logs l
           WHERE l.card_id=c.id AND l.rating=1 AND l.reviewed_at >= now()-interval '7 days')))
  AND NOT c.retired AND NOT n.suspended AND NOT n.trashed
  AND (sqlc.arg(filter)::int <> 1 OR (NOT d.archived AND c.id NOT IN (
       SELECT h.card_id FROM held_cards h JOIN decks limited ON limited.id=h.deck_id WHERE limited.user_id=sqlc.arg(user_id))))
  AND d.user_id = sqlc.arg(user_id)
  AND (
    sqlc.arg(filter)::int = 2
    OR (sqlc.arg(filter)::int = 1 AND c.due_at <= NOW())
    OR (sqlc.arg(filter)::int = 3 AND c.due_at > NOW())
  )
-- In mixed sessions, prioritize learned cards, separate siblings and rotate decks.
ORDER BY
    CASE WHEN sqlc.arg(focus)='coach' THEN row_number() OVER (PARTITION BY d.id ORDER BY coach.score DESC,c.due_at,c.public_id) END,
    coach.score DESC,
    CASE WHEN sqlc.arg(deck_public_id)::text = '' OR sqlc.arg(filter)::int=1 THEN
        c.last_reviewed_at IS NULL AND c.repetitions = 0 AND c.lapses = 0 END,
    CASE WHEN sqlc.arg(deck_public_id)::text = '' THEN
        ROW_NUMBER() OVER (PARTITION BY n.id ORDER BY c.due_at, c.public_id) END,
    CASE WHEN sqlc.arg(deck_public_id)::text = '' THEN
        ROW_NUMBER() OVER (PARTITION BY d.id ORDER BY c.due_at, c.public_id) END,
    c.due_at, c.last_reviewed_at NULLS FIRST, c.public_id
LIMIT sqlc.arg(limit_count)
OFFSET sqlc.arg(offset_count);

-- name: GetCardByPublicID :one
SELECT c.*, d.user_id
FROM cards c
JOIN notes n ON n.id = c.note_id
JOIN decks d ON d.id = n.deck_id AND NOT d.in_trash
WHERE c.public_id = $1 AND NOT c.retired AND NOT n.suspended AND NOT n.trashed LIMIT 1;

-- name: ListNoteCardStates :many
SELECT id, template, retired FROM cards WHERE note_id = $1;

-- name: SetCardRetired :exec
UPDATE cards SET retired = $2, updated_at = NOW() WHERE id = $1;
