-- name: CreateAgentJob :one
INSERT INTO agent_jobs (id, user_id, title, model, endpoint, target, total, step, work, parent_id)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
RETURNING *;

-- name: ListAgentJobs :many
SELECT j.id, j.title, j.status, j.step, j.completed, j.total, j.model, j.target, j.created_at, j.deck_id, j.error,
    COALESCE(d.public_id,'')::text AS destination, COALESCE(d.name,'')::text AS destination_name,
    CASE WHEN jsonb_typeof(j.work->'Cards')='array' THEN jsonb_array_length(j.work->'Cards') ELSE 0 END::int AS drafted,
    COALESCE((j.review->>'Count')::int,0)::int AS decided,
    (d.id IS NULL AND COALESCE(NULLIF(j.review->>'Deck',''),j.work->>'Destination','') <> '')::boolean AS missing_deck
FROM agent_jobs j
LEFT JOIN decks d ON NOT d.in_trash AND d.user_id=j.user_id AND d.public_id=COALESCE(j.deck_id,j.work->>'Destination')
WHERE j.user_id=sqlc.arg(user_id)
  AND (sqlc.arg(search)::text='' OR strpos(lower(concat_ws(' ', j.title, d.name)),lower(sqlc.arg(search)))>0
       OR EXISTS (SELECT 1 FROM jsonb_array_elements(NULLIF(j.work->'Turns','null'::jsonb)) turn
                  WHERE strpos(lower(concat_ws(' ', turn->>'request', turn->>'reply')),lower(sqlc.arg(search)))>0))
  AND NOT EXISTS (SELECT 1 FROM agent_jobs child WHERE child.parent_id=j.id AND child.user_id=j.user_id)
ORDER BY j.created_at DESC;

-- name: GetAgentJob :one
SELECT * FROM agent_jobs WHERE id = $1 AND user_id = $2;

-- name: CancelAgentJob :one
UPDATE agent_jobs SET status='cancelled', claim='', updated_at=NOW()
WHERE id=$1 AND user_id=$2 AND status IN ('queued','running') RETURNING *;

-- name: RetryAgentJob :one
UPDATE agent_jobs SET status='queued', error='', updated_at=NOW()
WHERE id=$1 AND user_id=$2 AND status IN ('failed','cancelled') RETURNING *;

-- name: DeleteAgentJob :execrows
DELETE FROM agent_jobs WHERE id=$1 AND user_id=$2;

-- name: ClaimAgentJob :one
UPDATE agent_jobs SET status='running', claim=$1, updated_at=NOW()
WHERE id = (SELECT id FROM agent_jobs
    WHERE status='queued' OR (status='running' AND updated_at < NOW() - INTERVAL '30 seconds')
    ORDER BY updated_at LIMIT 1 FOR UPDATE SKIP LOCKED)
RETURNING *;

-- name: HeartbeatAgentJob :execrows
UPDATE agent_jobs SET updated_at=NOW() WHERE id=$1 AND claim=$2 AND status='running';

-- name: SaveAgentCards :execrows
UPDATE agent_jobs SET work=jsonb_set(work, '{Cards}', sqlc.arg(cards)::jsonb), updated_at=NOW()
WHERE id=$1 AND claim=$2 AND status='running';

-- name: SaveAgentStep :execrows
UPDATE agent_jobs SET status=$3, step=$4, completed=$5, error=$6, work=$7, title=$8, target=$9, total=$10, claim='', updated_at=NOW()
WHERE id=$1 AND claim=$2 AND status='running';

-- name: LockAgentJob :one
SELECT * FROM agent_jobs WHERE id=$1 AND user_id=$2 FOR UPDATE;

-- name: SaveAgentReview :one
UPDATE agent_jobs SET review=$3, deck_id=$4
WHERE id=$1 AND user_id=$2 RETURNING *;

-- name: PublishAgentJob :exec
UPDATE agent_jobs SET status='published', deck_id=$3, title=$4, work=$5, updated_at=NOW()
WHERE id=$1 AND user_id=$2;

-- name: SaveDocument :exec
INSERT INTO agent_documents(id,user_id,name,body) VALUES($1,$2,$3,$4);

-- name: ListDocuments :many
SELECT id,name,char_length(body)::INT AS characters,
       (summaries <> '{}'::jsonb) AS analyzed
FROM agent_documents WHERE user_id=$1 ORDER BY created_at DESC;

-- name: GetDocument :one
SELECT * FROM agent_documents WHERE id=$1 AND user_id=$2;

-- name: SaveDocumentSummary :exec
UPDATE agent_documents SET summaries=summaries || sqlc.arg(summary)::jsonb
WHERE id=$1 AND user_id=$2;

-- name: DeleteDocument :execrows
DELETE FROM agent_documents WHERE id=$1 AND user_id=$2;

-- name: AgentDeckNotes :many
SELECT n.public_id, COALESCE(n.fields->>'front','')::text AS front, COALESCE(n.fields->>'back','')::text AS back
FROM notes n JOIN decks d ON n.deck_id=d.id JOIN card_types t ON t.id=n.card_type_id
WHERE d.user_id=$1 AND d.public_id=$2 AND t.name='basic' AND NOT n.trashed
ORDER BY jsonb_exists(sqlc.arg(priority)::jsonb, n.public_id) DESC, n.updated_at DESC, n.id DESC
LIMIT (40 + jsonb_array_length(sqlc.arg(priority)::jsonb));

-- name: ApplyAgentEdit :execrows
UPDATE notes n SET fields = n.fields || sqlc.arg(changes)::jsonb, updated_at=NOW()
FROM decks d, card_types t
WHERE d.id=n.deck_id AND d.user_id=$1 AND d.public_id=$2 AND t.id=n.card_type_id AND NOT n.trashed
AND n.public_id=$3 AND ((t.name='basic' AND n.fields->>'front'=sqlc.arg(original_front)::text AND jsonb_exists(sqlc.arg(changes)::jsonb,'front'))
 OR (t.name='cloze' AND n.fields->>'text'=sqlc.arg(original_front)::text AND jsonb_exists(sqlc.arg(changes)::jsonb,'text'))) AND n.fields->>'back'=sqlc.arg(original_back)::text;

-- name: AgentFrontExists :one
SELECT EXISTS(SELECT 1 FROM notes n JOIN decks d ON d.id=n.deck_id AND NOT d.in_trash
WHERE d.user_id=$1 AND d.public_id=$2 AND NOT n.trashed AND n.public_id<>$3
AND lower(trim(regexp_replace(regexp_replace(coalesce(n.fields->>'text',n.fields->>'front'), '</?(b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<img src="data:image/[^"]+">|<span style="color: ?#[a-f0-9]{6};?">|</span>', '', 'gi'), '[[:space:]]+', ' ', 'g')))=lower(trim(regexp_replace(regexp_replace(sqlc.arg(front)::text, '</?(b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<img src="data:image/[^"]+">|<span style="color: ?#[a-f0-9]{6};?">|</span>', '', 'gi'), '[[:space:]]+', ' ', 'g'))));
