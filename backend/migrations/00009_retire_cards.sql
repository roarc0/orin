-- +goose Up
-- Keep review history when a cloze marker is removed from a note.
ALTER TABLE cards ADD COLUMN retired BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE cards DROP COLUMN retired;
