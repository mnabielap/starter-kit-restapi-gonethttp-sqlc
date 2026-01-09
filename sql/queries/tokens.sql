-- name: CreateToken :one
INSERT INTO tokens (user_id, token, type, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetToken :one
SELECT * FROM tokens
WHERE token = $1 AND type = $2 LIMIT 1;

-- name: DeleteToken :exec
DELETE FROM tokens
WHERE id = $1;

-- name: DeleteTokensByUserAndType :exec
DELETE FROM tokens
WHERE user_id = $1 AND type = $2;