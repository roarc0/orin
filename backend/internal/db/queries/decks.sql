-- name: ListDecks :many
SELECT d.*,
    COUNT(c.id)::INT AS card_count,
    COUNT(c.id) FILTER (WHERE c.due_at <= NOW() AND NOT n.suspended AND NOT d.archived AND h.card_id IS NULL)::INT AS due_count,
    COUNT(c.id) FILTER (WHERE c.due_at<=now() AND NOT n.suspended AND NOT d.archived AND h.card_id IS NULL AND c.last_reviewed_at IS NULL AND c.repetitions=0 AND c.lapses=0)::int AS new_count,
    COUNT(c.id) FILTER (WHERE c.due_at<=now() AND NOT n.suspended AND NOT d.archived AND (c.last_reviewed_at IS NOT NULL OR c.lapses>0 OR c.repetitions>0) AND c.repetitions<2)::int AS learning_count,
    COUNT(c.id) FILTER (WHERE c.interval_days>=21 AND c.repetitions>0)::int AS mature_count,
    COUNT(h.card_id)::int AS held_count,
    coalesce(extract(epoch from max(c.last_reviewed_at)),0)::bigint AS last_studied,
    COUNT(c.id) FILTER (WHERE n.suspended)::INT AS suspended_count
FROM decks d
LEFT JOIN notes n ON n.deck_id = d.id AND NOT n.trashed
LEFT JOIN cards c ON c.note_id = n.id AND NOT c.retired
LEFT JOIN held_cards h ON h.card_id=c.id AND h.deck_id=d.id
WHERE d.user_id = $1 AND NOT d.in_trash
GROUP BY d.id
ORDER BY d.created_at DESC;

-- name: CreateDeck :one
INSERT INTO decks (public_id, user_id, name, description, color, icon,topics,new_limit,study_zone,pinned,archived)
VALUES ($1, $2, $3, $4, $5, $6, $7, coalesce(sqlc.narg(new_limit)::int,-1), coalesce(nullif(sqlc.arg(study_zone)::text,''),'UTC'),sqlc.arg(pinned),sqlc.arg(archived))
RETURNING *;

-- name: GetDeckByPublicID :one
SELECT d.*,
    COUNT(c.id)::INT AS card_count,
    COUNT(c.id) FILTER (WHERE c.due_at <= NOW() AND NOT n.suspended AND NOT d.archived AND h.card_id IS NULL)::INT AS due_count,
    COUNT(c.id) FILTER (WHERE c.due_at<=now() AND NOT n.suspended AND NOT d.archived AND h.card_id IS NULL AND c.last_reviewed_at IS NULL AND c.repetitions=0 AND c.lapses=0)::int AS new_count,
    COUNT(c.id) FILTER (WHERE c.due_at<=now() AND NOT n.suspended AND NOT d.archived AND (c.last_reviewed_at IS NOT NULL OR c.lapses>0 OR c.repetitions>0) AND c.repetitions<2)::int AS learning_count,
    COUNT(c.id) FILTER (WHERE c.interval_days>=21 AND c.repetitions>0)::int AS mature_count,
    COUNT(h.card_id)::int AS held_count,
    coalesce(extract(epoch from max(c.last_reviewed_at)),0)::bigint AS last_studied,
    COUNT(c.id) FILTER (WHERE n.suspended)::INT AS suspended_count
FROM decks d
LEFT JOIN notes n ON n.deck_id = d.id AND NOT n.trashed
LEFT JOIN cards c ON c.note_id = n.id AND NOT c.retired
LEFT JOIN held_cards h ON h.card_id=c.id AND h.deck_id=d.id
WHERE d.public_id = $1 AND d.user_id = $2 AND NOT d.in_trash
GROUP BY d.id;

-- name: UpdateDeck :one
UPDATE decks SET name = $3, description = $4,
    color = COALESCE(sqlc.narg(color), color),
    icon = COALESCE(sqlc.narg(icon), icon),
    pinned = coalesce(sqlc.narg(pinned),pinned), archived = coalesce(sqlc.narg(archived),archived),
    topics = coalesce(sqlc.narg(topics),topics), new_limit = coalesce(sqlc.narg(new_limit),new_limit),
    study_zone = coalesce(nullif(sqlc.arg(study_zone)::text,''),study_zone),
    updated_at = NOW()
WHERE public_id = $1 AND user_id = $2 AND NOT in_trash RETURNING *;

-- name: DeleteDeck :exec
DELETE FROM decks WHERE public_id = $1 AND user_id = $2;

-- name: DuplicateDeck :one
WITH source AS (
  SELECT src.* FROM decks src WHERE NOT src.in_trash AND src.public_id=sqlc.arg(source_id) AND src.user_id=sqlc.arg(owner)
), clone AS (
  INSERT INTO decks(public_id,user_id,name,description,color,icon,topics,new_limit,study_zone)
  SELECT sqlc.arg(clone_id),user_id,sqlc.arg(clone_name),description,color,icon,topics,new_limit,study_zone FROM source
  RETURNING *
), originals AS (
  SELECT n.*,gen_random_uuid()::text AS new_id FROM notes n JOIN source s ON s.id=n.deck_id WHERE NOT n.trashed
), copies AS (
  INSERT INTO notes(public_id,deck_id,card_type_id,fields)
  SELECT o.new_id,d.id,o.card_type_id,o.fields FROM originals o CROSS JOIN clone d RETURNING id,public_id
), fresh AS (
  INSERT INTO cards(public_id,note_id,template)
  SELECT gen_random_uuid()::text,n.id,c.template FROM copies n JOIN originals o ON o.new_id=n.public_id
  JOIN cards c ON c.note_id=o.id WHERE NOT c.retired
)
SELECT * FROM clone;

-- name: ListDeckTrash :many
SELECT public_id,name FROM decks WHERE user_id=$1 AND in_trash ORDER BY updated_at DESC;

-- name: SetDeckTrash :execrows
UPDATE decks SET in_trash=$3,updated_at=now() WHERE user_id=$1 AND public_id=$2 AND in_trash<>$3;

-- name: SetTopics :execrows
WITH locked AS (
 SELECT d.id,d.public_id FROM decks d
 WHERE d.user_id=sqlc.arg(owner) AND NOT d.in_trash
 AND d.topics=(sqlc.arg(changes)::jsonb->d.public_id->>'before')
 ORDER BY d.id FOR UPDATE
)
UPDATE decks d SET topics=sqlc.arg(changes)::jsonb->locked.public_id->>'after', updated_at=now()
FROM locked WHERE d.id=locked.id AND (SELECT count(*) FROM locked)=sqlc.arg(expected)::int;
