-- +goose Up
-- The worker owns work. Review decisions must survive concurrent checkpoints.
ALTER TABLE agent_jobs ADD COLUMN review JSONB NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE agent_jobs DROP COLUMN review;
