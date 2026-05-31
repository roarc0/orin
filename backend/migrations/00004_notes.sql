-- +goose Up
CREATE TABLE notes (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id    TEXT NOT NULL UNIQUE,
    deck_id      BIGINT NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    card_type_id BIGINT NOT NULL REFERENCES card_types(id),
    fields       JSONB NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notes_deck_id ON notes(deck_id);

-- +goose Down
DROP TABLE notes;
