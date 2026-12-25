-- +goose Up
ALTER TABLE notes ADD COLUMN suspended boolean NOT NULL DEFAULT false,
                  ADD COLUMN trashed boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE notes DROP COLUMN suspended, DROP COLUMN trashed;
