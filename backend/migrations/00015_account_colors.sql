-- +goose Up
ALTER TABLE users ADD COLUMN primary_color TEXT NOT NULL DEFAULT '',
                  ADD COLUMN secondary_color TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE users DROP COLUMN primary_color, DROP COLUMN secondary_color;
