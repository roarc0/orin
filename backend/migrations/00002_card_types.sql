-- +goose Up
CREATE TABLE card_types (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id  TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL UNIQUE,
    template   JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO card_types (public_id, name, template) VALUES
    ('basic0000000000000000001', 'basic', '{"fields": ["front", "back"]}'),
    ('cloze0000000000000000001', 'cloze', '{"fields": ["text"]}');

-- +goose Down
DROP TABLE card_types;
