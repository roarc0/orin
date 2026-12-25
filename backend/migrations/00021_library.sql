-- +goose Up
ALTER TABLE decks
  ADD COLUMN pinned boolean NOT NULL DEFAULT false,
  ADD COLUMN archived boolean NOT NULL DEFAULT false,
  ADD COLUMN topics text NOT NULL DEFAULT '',
  ADD COLUMN new_limit integer NOT NULL DEFAULT -1 CHECK (new_limit >= -1),
  ADD COLUMN study_zone text NOT NULL DEFAULT 'UTC';

-- A new card spends one slot on its first review, including Again. Undo deletes that log.
CREATE VIEW held_cards AS
SELECT d.id AS deck_id, held.id AS card_id
FROM decks d
CROSS JOIN LATERAL (
    SELECT c.id FROM cards c JOIN notes n ON n.id=c.note_id
    WHERE n.deck_id=d.id AND NOT n.suspended AND NOT n.trashed AND NOT c.retired
      AND c.last_reviewed_at IS NULL AND c.repetitions=0 AND c.lapses=0 AND c.due_at<=now()
    ORDER BY c.due_at,c.public_id
    OFFSET greatest(0,d.new_limit - (
        SELECT count(*) FROM notes seen JOIN cards sc ON sc.note_id=seen.id
        WHERE seen.deck_id=d.id AND sc.last_reviewed_at >= date_trunc('day',now(),d.study_zone)
          AND (SELECT min(l.reviewed_at) FROM review_logs l WHERE l.card_id=sc.id) >= date_trunc('day',now(),d.study_zone)
    ))
) held WHERE d.new_limit>=0;

-- +goose Down
DROP VIEW held_cards;
ALTER TABLE decks DROP COLUMN pinned, DROP COLUMN archived, DROP COLUMN topics, DROP COLUMN new_limit, DROP COLUMN study_zone;
