-- +goose Up
ALTER TABLE decks ADD COLUMN in_trash boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE decks DROP COLUMN in_trash;
