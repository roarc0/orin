-- +goose Up
CREATE TABLE transfer_jobs (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id    TEXT NOT NULL UNIQUE,
    user_id      BIGINT NOT NULL REFERENCES users(id),
    direction    TEXT NOT NULL CHECK (direction IN ('import', 'export')),
    format       TEXT NOT NULL,
    scope        TEXT NOT NULL,
    scope_id     TEXT,
    status       TEXT NOT NULL DEFAULT 'pending',
    artifact_url TEXT,
    error        TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_transfer_jobs_user_id ON transfer_jobs(user_id);

-- +goose Down
DROP TABLE transfer_jobs;
