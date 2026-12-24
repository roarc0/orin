-- +goose Up
ALTER TABLE notes ADD COLUMN flagged BOOLEAN NOT NULL DEFAULT FALSE;
CREATE INDEX idx_notes_flagged ON notes(deck_id) WHERE flagged;

-- +goose Down
ALTER TABLE notes DROP COLUMN flagged;
