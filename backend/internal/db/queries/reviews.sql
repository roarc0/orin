-- name: RecordReview :one
WITH previous AS (
    SELECT c.*
    FROM cards c
    JOIN notes n ON n.id = c.note_id
    JOIN decks d ON d.id = n.deck_id AND NOT d.in_trash
    WHERE c.public_id = sqlc.arg(public_id) AND d.user_id = sqlc.arg(user_id)
      AND NOT c.retired AND NOT n.suspended AND NOT n.trashed AND c.due_at <= NOW() AND c.due_at=sqlc.arg(expected_due_at)::timestamptz AND NOT d.archived
      AND NOT EXISTS (SELECT 1 FROM held_cards h WHERE h.deck_id=d.id AND h.card_id=c.id)
    FOR UPDATE OF c
), graded AS (
    UPDATE cards c
    SET due_at = sqlc.arg(due_at), interval_days = sqlc.arg(interval_days),
        ease_factor = sqlc.arg(ease_factor), repetitions = sqlc.arg(repetitions),
        lapses = sqlc.arg(lapses), last_reviewed_at = sqlc.arg(reviewed_at), updated_at = NOW()
    FROM previous p WHERE c.id = p.id AND c.due_at <= NOW()
    RETURNING c.id, c.note_id, c.interval_days, c.ease_factor, c.last_reviewed_at, c.lapses
), paused AS (
    -- Like Anki leeches: set the note aside at 8 misses, then again every 4 if it keeps failing.
    UPDATE notes n SET suspended = TRUE, flagged = TRUE, updated_at = NOW()
    FROM graded g JOIN previous p ON p.id = g.id
    WHERE n.id = g.note_id AND g.lapses > p.lapses AND g.lapses >= 8 AND g.lapses % 4 = 0
    RETURNING n.id
), logged AS (
    INSERT INTO review_logs (card_id, rating, interval_days, ease_factor, reviewed_at)
    SELECT id, sqlc.arg(rating)::int, interval_days, ease_factor, last_reviewed_at FROM graded
    RETURNING id
)
INSERT INTO review_undo (user_id, review_id, due_at, interval_days, ease_factor, repetitions, lapses, last_reviewed_at)
SELECT sqlc.arg(user_id), l.id, p.due_at, p.interval_days, p.ease_factor, p.repetitions, p.lapses, p.last_reviewed_at
FROM previous p CROSS JOIN logged l
ON CONFLICT (user_id) DO UPDATE SET
    review_id = EXCLUDED.review_id, due_at = EXCLUDED.due_at,
    interval_days = EXCLUDED.interval_days, ease_factor = EXCLUDED.ease_factor,
    repetitions = EXCLUDED.repetitions, lapses = EXCLUDED.lapses,
    last_reviewed_at = EXCLUDED.last_reviewed_at
RETURNING review_id, EXISTS (SELECT 1 FROM paused)::boolean AS paused;

-- name: UndoReview :one
WITH target AS (
    SELECT u.*, l.card_id, l.reviewed_at
    FROM review_undo u JOIN review_logs l ON l.id = u.review_id
    WHERE u.user_id = $1 AND u.review_id = $2
    FOR UPDATE OF u
), restored AS (
    UPDATE cards c
    SET due_at = t.due_at, interval_days = t.interval_days, ease_factor = t.ease_factor,
        repetitions = t.repetitions, lapses = t.lapses,
        last_reviewed_at = t.last_reviewed_at, updated_at = NOW()
    FROM target t
    WHERE c.id = t.card_id AND NOT c.retired AND c.last_reviewed_at = t.reviewed_at
    RETURNING t.review_id
), resumed AS (
    -- Lapses here predate the restore, so this only matches a rating that added a miss.
    UPDATE notes n SET suspended = FALSE, flagged = FALSE, updated_at = NOW()
    FROM target t JOIN cards c ON c.id = t.card_id
    WHERE n.id = c.note_id AND n.suspended AND n.flagged AND c.lapses > t.lapses AND c.lapses >= 8
      AND EXISTS (SELECT 1 FROM restored)
)
DELETE FROM review_logs WHERE id IN (SELECT review_id FROM restored)
RETURNING id;

-- name: StudyDays :many
SELECT d.public_id, (sqlc.arg(today)::date - (l.reviewed_at AT TIME ZONE sqlc.arg(zone)::text)::date)::int AS days_ago,
    count(*)::int AS reviews, count(*) FILTER (WHERE l.rating=1)::int AS missed,
    count(*) FILTER (WHERE (l.reviewed_at AT TIME ZONE sqlc.arg(zone)::text)::date=sqlc.arg(today)::date
        AND NOT EXISTS (SELECT 1 FROM review_logs earlier
        WHERE earlier.card_id=l.card_id AND (earlier.reviewed_at,earlier.id)<(l.reviewed_at,l.id)))::int AS introduced
FROM review_logs l
JOIN cards c ON c.id=l.card_id JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
WHERE d.user_id=sqlc.arg(owner)
GROUP BY d.public_id, days_ago;

-- name: StudySchedule :many
SELECT d.public_id, d.name,
    GREATEST(0, (c.due_at AT TIME ZONE sqlc.arg(zone)::text)::date - sqlc.arg(today)::date)::int AS day_index,
    count(c.id)::int AS scheduled, count(*) FILTER (WHERE c.due_at<=sqlc.arg(current_time_at)::timestamptz)::int AS due,
    count(*) FILTER (WHERE c.lapses>=2)::int AS difficult,
    count(coach.card_id)::int AS recommended,
    COALESCE(bool_or((c.last_reviewed_at IS NOT NULL OR c.repetitions>0 OR c.lapses>0)
      AND NOT EXISTS (SELECT 1 FROM review_logs l WHERE l.card_id=c.id)),false)::boolean AS missing_history
FROM decks d LEFT JOIN notes n ON n.deck_id=d.id AND NOT d.archived AND NOT n.suspended AND NOT n.trashed
LEFT JOIN cards c ON c.note_id=n.id AND NOT c.retired
    AND c.id NOT IN (SELECT h.card_id FROM held_cards h JOIN decks limited ON limited.id=h.deck_id WHERE limited.user_id=sqlc.arg(owner))
LEFT JOIN coach_cards coach ON coach.card_id=c.id
WHERE NOT d.in_trash AND d.user_id=sqlc.arg(owner)
GROUP BY d.public_id,d.name,day_index ORDER BY d.name,d.public_id;

-- name: StudySettingsFor :one
SELECT * FROM study_settings WHERE user_id = $1;

-- name: SaveStudySettings :exec
INSERT INTO study_settings (user_id, fsrs, retention, daily_goal) VALUES ($1,$2,$3,$4)
ON CONFLICT (user_id) DO UPDATE SET fsrs=excluded.fsrs, retention=excluded.retention, daily_goal=excluded.daily_goal;

-- name: RecallHistory :many
SELECT c.public_id, l.reviewed_at, l.rating
FROM cards c JOIN review_logs l ON l.card_id=c.id
JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
WHERE d.user_id=sqlc.arg(owner) AND c.public_id IN (SELECT jsonb_array_elements_text(sqlc.arg(ids)::jsonb))
ORDER BY l.reviewed_at,l.id;
