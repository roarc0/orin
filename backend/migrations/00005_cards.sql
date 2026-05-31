-- +goose Up
CREATE TABLE cards (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id        TEXT NOT NULL UNIQUE,
    note_id          BIGINT NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
    template         TEXT NOT NULL DEFAULT 'front',
    due_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    interval_days    FLOAT NOT NULL DEFAULT 1,
    ease_factor      FLOAT NOT NULL DEFAULT 2.5,
    repetitions      INT NOT NULL DEFAULT 0,
    lapses           INT NOT NULL DEFAULT 0,
    last_reviewed_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_cards_note_id ON cards(note_id);
CREATE INDEX idx_cards_due_at  ON cards(due_at);

-- +goose Down
DROP TABLE cards;
