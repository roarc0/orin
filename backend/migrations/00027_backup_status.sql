-- +goose Up
CREATE TABLE backup_status (
 singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
 verified_at timestamptz NOT NULL
);
-- +goose Down
DROP TABLE backup_status;
