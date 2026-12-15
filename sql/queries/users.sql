-- name: CreateUser :one
-- Le commentaire ci-dessus n'est pas decoratif : il nomme la methode Go
-- generee et annonce la forme du resultat. :one signifie "exactement
-- une ligne", ce que garantit le RETURNING.
INSERT INTO users (id, created_at, updated_at, name)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE name = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: GetUsers :many
SELECT * FROM users ORDER BY name;
