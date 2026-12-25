-- +goose Up
-- The refresh token is encrypted by the server; it only grants the openid, email and profile scopes.
ALTER TABLE users ADD COLUMN google_refresh BYTEA;
ALTER TABLE users ADD COLUMN picture_checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

-- +goose Down
ALTER TABLE users DROP COLUMN picture_checked_at;
ALTER TABLE users DROP COLUMN google_refresh;
