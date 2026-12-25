-- +goose Up
ALTER TABLE users ADD COLUMN picture TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN picture;
