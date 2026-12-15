-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetFeeds :many
-- La jointure rapatrie le nom du createur : une seule requete plutot
-- qu'un SELECT par flux, ce qui serait le probleme N+1.
SELECT feeds.name, feeds.url, users.name AS user_name
FROM feeds
JOIN users ON users.id = feeds.user_id
ORDER BY feeds.name;

-- name: GetFeedByURL :one
SELECT * FROM feeds WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET last_fetched_at = $2, updated_at = $2
WHERE id = $1;

-- name: GetNextFeedToFetch :one
-- NULLS FIRST fait passer les flux jamais recuperes avant les autres :
-- sans cette clause, PostgreSQL place les NULL en DERNIER sur un tri
-- ascendant, et un flux neuf attendrait indefiniment.
SELECT * FROM feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;
