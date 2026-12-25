-- +goose Up
CREATE TABLE user_progress (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    slot text NOT NULL,
    job_id text REFERENCES agent_jobs(id) ON DELETE CASCADE,
    payload text NOT NULL,
    revision integer NOT NULL DEFAULT 1,
    PRIMARY KEY (user_id, slot)
);

-- +goose Down
DROP TABLE user_progress;
