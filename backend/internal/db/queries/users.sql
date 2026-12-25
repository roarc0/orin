-- name: GetUserBySubject :one
SELECT * FROM users WHERE external_subject = $1 LIMIT 1;

-- name: GetUserByPublicID :one
SELECT * FROM users WHERE public_id = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO users (public_id, external_subject, email, display_name)
VALUES ($1, $2, $3, $4)
ON CONFLICT (external_subject) DO UPDATE SET external_subject = EXCLUDED.external_subject
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET email = $2, display_name = $3, updated_at = NOW()
WHERE id = $1 RETURNING *;

-- name: SaveTheme :execrows
UPDATE users SET theme = $2, primary_color = $3, secondary_color = $4, updated_at = NOW() WHERE external_subject = $1;

-- name: StartSession :exec
WITH account AS (
    INSERT INTO users(public_id, external_subject, email, display_name, picture, google_refresh)
    VALUES ($1, $2, $3, $4, $6, sqlc.narg(google_refresh))
    ON CONFLICT (external_subject) DO UPDATE SET
        email = EXCLUDED.email, display_name = EXCLUDED.display_name, picture = EXCLUDED.picture,
        google_refresh = COALESCE(EXCLUDED.google_refresh, users.google_refresh), picture_checked_at = NOW(), updated_at = NOW()
    RETURNING id
)
INSERT INTO login_sessions(token_hash, user_id, expires_at)
SELECT $5, id, NOW() + INTERVAL '30 days' FROM account;

-- name: SessionUser :one
SELECT u.* FROM login_sessions s JOIN users u ON u.id=s.user_id
WHERE s.token_hash=$1 AND s.expires_at > NOW();

-- name: EndSession :exec
DELETE FROM login_sessions WHERE token_hash=$1 OR expires_at <= NOW();

-- name: ClaimPictureRefresh :one
-- Claims the daily profile refresh so concurrent requests fetch Google only once.
UPDATE users SET picture_checked_at = NOW()
WHERE external_subject = $1 AND google_refresh IS NOT NULL AND picture_checked_at < NOW() - INTERVAL '1 day'
RETURNING google_refresh;

-- name: SavePicture :exec
UPDATE users SET picture = $2, updated_at = NOW() WHERE external_subject = $1;

-- name: ForgetGoogleRefresh :exec
UPDATE users SET google_refresh = NULL WHERE external_subject = $1;

-- name: GetProgress :one
SELECT * FROM user_progress WHERE user_id = $1 AND slot = $2;

-- name: CreateProgress :one
INSERT INTO user_progress (user_id, slot, job_id, payload)
SELECT sqlc.arg(user_id)::bigint, sqlc.arg(slot)::text, NULLIF(sqlc.arg(job)::text, ''), sqlc.arg(payload)::text
WHERE sqlc.arg(job)::text = '' OR EXISTS (
    SELECT 1 FROM agent_jobs WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(job)
)
ON CONFLICT DO NOTHING RETURNING *;

-- name: UpdateProgress :one
UPDATE user_progress SET payload = sqlc.arg(payload), revision = revision + 1
WHERE user_id = sqlc.arg(user_id) AND slot = sqlc.arg(slot) AND revision = sqlc.arg(revision)
RETURNING *;

-- name: AccountData :one
SELECT jsonb_build_object(
 'profile',jsonb_build_object('id',u.public_id,'email',u.email,'name',u.display_name,'theme',u.theme,'primary',u.primary_color,'secondary',u.secondary_color,'created',u.created_at),
 'settings',(SELECT to_jsonb(s) FROM study_settings s WHERE s.user_id=u.id),
 'progress',(SELECT jsonb_agg(p) FROM user_progress p WHERE p.user_id=u.id),
 'decks',(SELECT jsonb_agg(d) FROM decks d WHERE d.user_id=u.id),
 'notes',(SELECT jsonb_agg(n) FROM notes n JOIN decks d ON d.id=n.deck_id WHERE d.user_id=u.id),
 'cards',(SELECT jsonb_agg(c) FROM cards c JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id WHERE d.user_id=u.id),
 'reviews',(SELECT jsonb_agg(r) FROM review_logs r JOIN cards c ON c.id=r.card_id JOIN notes n ON n.id=c.note_id JOIN decks d ON d.id=n.deck_id WHERE d.user_id=u.id),
 'documents',(SELECT jsonb_agg(a) FROM agent_documents a WHERE a.user_id=u.id),
 'jobs',(SELECT jsonb_agg(to_jsonb(j)-'claim'-'endpoint') FROM agent_jobs j WHERE j.user_id=u.id),
 'transfers',(SELECT jsonb_agg(to_jsonb(t)-'artifact_url') FROM transfer_jobs t WHERE t.user_id=u.id)
)::jsonb AS data FROM users u WHERE u.external_subject=$1;

-- name: DeleteAccount :execrows
WITH mine AS (SELECT u.id FROM users u WHERE u.external_subject=$1 AND u.public_id=$2 FOR UPDATE),
removed AS (DELETE FROM transfer_jobs WHERE user_id IN (SELECT id FROM mine))
DELETE FROM users WHERE id IN (SELECT id FROM mine);
