-- +goose Up
CREATE TABLE agent_jobs (
    id TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    model TEXT NOT NULL,
    endpoint TEXT NOT NULL,
    target INT NOT NULL,
    status TEXT NOT NULL DEFAULT 'queued' CHECK (status IN ('queued','running','ready','failed','cancelled','published')),
    step TEXT NOT NULL,
    completed INT NOT NULL DEFAULT 0,
    total INT NOT NULL,
    error TEXT NOT NULL DEFAULT '',
    work JSONB NOT NULL,
    claim TEXT NOT NULL DEFAULT '',
    deck_id TEXT REFERENCES decks(public_id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX agent_history ON agent_jobs(user_id, created_at DESC);
CREATE INDEX agent_queue ON agent_jobs(updated_at) WHERE status IN ('queued','running');

-- +goose Down
DROP TABLE agent_jobs;
