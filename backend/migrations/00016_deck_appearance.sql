-- +goose Up
ALTER TABLE decks
    ADD COLUMN color TEXT NOT NULL DEFAULT '',
    ADD COLUMN icon  TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE decks DROP COLUMN icon, DROP COLUMN color;
