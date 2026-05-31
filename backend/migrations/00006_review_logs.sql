-- +goose Up
CREATE TABLE review_logs (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id       BIGINT NOT NULL REFERENCES cards(id),
    rating        INT NOT NULL,
    interval_days FLOAT NOT NULL,
    ease_factor   FLOAT NOT NULL,
    reviewed_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_review_logs_card_id ON review_logs(card_id);

-- +goose Down
DROP TABLE review_logs;
