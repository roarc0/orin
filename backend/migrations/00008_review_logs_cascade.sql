-- +goose Up
ALTER TABLE review_logs DROP CONSTRAINT review_logs_card_id_fkey;
ALTER TABLE review_logs ADD CONSTRAINT review_logs_card_id_fkey FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE review_logs DROP CONSTRAINT review_logs_card_id_fkey;
ALTER TABLE review_logs ADD CONSTRAINT review_logs_card_id_fkey FOREIGN KEY (card_id) REFERENCES cards(id);
