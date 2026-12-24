-- +goose Up
-- Only the most recent rating per user is undoable.
CREATE TABLE review_undo (
    user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    review_id        BIGINT NOT NULL UNIQUE REFERENCES review_logs(id) ON DELETE CASCADE,
    due_at           TIMESTAMPTZ NOT NULL,
    interval_days    FLOAT NOT NULL,
    ease_factor      FLOAT NOT NULL,
    repetitions      INT NOT NULL,
    lapses           INT NOT NULL,
    last_reviewed_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE review_undo;
