-- name: GetCardTypeByPublicID :one
SELECT * FROM card_types WHERE public_id = $1 LIMIT 1;

-- name: GetCardTypeByName :one
SELECT * FROM card_types WHERE name = $1 LIMIT 1;

-- name: ListCardTypes :many
SELECT * FROM card_types ORDER BY name;
