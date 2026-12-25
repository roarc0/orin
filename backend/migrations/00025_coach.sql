-- +goose Up
-- Two consecutive successful ratings retire a recommendation, even after repeated misses.
CREATE VIEW coach_cards AS
WITH recent AS (
 SELECT card_id, rating, row_number() OVER (PARTITION BY card_id ORDER BY reviewed_at DESC,id DESC) AS position
 FROM review_logs WHERE reviewed_at >= now()-interval '30 days'
)
SELECT card_id, sum((5-position)*CASE rating WHEN 1 THEN 3 WHEN 2 THEN 1 ELSE 0 END)::int AS score
FROM recent WHERE position<=4
GROUP BY card_id HAVING bool_or(position<=2 AND rating IN (1,2));

-- +goose Down
DROP VIEW coach_cards;
