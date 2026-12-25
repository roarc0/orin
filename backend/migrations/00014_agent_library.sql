-- +goose Up
CREATE TABLE agent_documents (
    id TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    body TEXT NOT NULL,
    summaries JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX agent_document_owner ON agent_documents(user_id, created_at DESC);
ALTER TABLE agent_jobs ADD COLUMN parent_id TEXT REFERENCES agent_jobs(id) ON DELETE SET NULL;
CREATE INDEX agent_revisions ON agent_jobs(parent_id);

-- +goose Down
ALTER TABLE agent_jobs DROP COLUMN parent_id;
DROP TABLE agent_documents;
