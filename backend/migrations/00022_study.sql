-- +goose Up
CREATE TABLE study_settings (
    user_id bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    fsrs boolean NOT NULL DEFAULT false,
    retention integer NOT NULL CHECK (retention BETWEEN 75 AND 97),
    daily_goal integer NOT NULL CHECK (daily_goal BETWEEN 0 AND 1000)
);

-- +goose Down
DROP TABLE study_settings;
