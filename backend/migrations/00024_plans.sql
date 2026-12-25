-- +goose Up
ALTER TABLE agent_jobs DROP CONSTRAINT agent_jobs_status_check;
ALTER TABLE agent_jobs ADD CHECK (status IN ('queued','running','planned','ready','failed','cancelled','published'));

-- +goose Down
UPDATE agent_jobs SET status='failed', error='Plan support removed. Start a new draft.' WHERE status='planned';
ALTER TABLE agent_jobs DROP CONSTRAINT agent_jobs_status_check;
ALTER TABLE agent_jobs ADD CHECK (status IN ('queued','running','ready','failed','cancelled','published'));
