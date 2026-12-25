-- +goose Up
ALTER TABLE users ADD COLUMN theme TEXT NOT NULL DEFAULT '';

CREATE TABLE login_sessions (
    token_hash BYTEA PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
CREATE INDEX login_expiry ON login_sessions(expires_at);

-- +goose Down
DROP TABLE login_sessions;
ALTER TABLE users DROP COLUMN theme;
