-- name: CreateFeedFollow :one
-- Une CTE (clause WITH) permet d'INSERER puis de JOINDRE le resultat
-- dans la meme requete : un seul aller-retour vers la base, et le
-- RETURNING seul ne pourrait pas rapporter les noms des tables liees.
WITH inserted_feed_follow AS (
    INSERT INTO feed_follows (id, created_at, updated_at, user_id, feed_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
SELECT
    inserted_feed_follow.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM inserted_feed_follow
INNER JOIN feeds ON feeds.id = inserted_feed_follow.feed_id
INNER JOIN users ON users.id = inserted_feed_follow.user_id;

-- name: GetFeedFollowsForUser :many
SELECT
    feed_follows.*,
    feeds.name AS feed_name,
    users.name AS user_name
FROM feed_follows
INNER JOIN feeds ON feeds.id = feed_follows.feed_id
INNER JOIN users ON users.id = feed_follows.user_id
WHERE feed_follows.user_id = $1
ORDER BY feeds.name;

-- name: DeleteFeedFollow :exec
-- La jointure sur l'URL evite d'avoir a chercher le flux d'abord :
-- une seule requete, pas deux.
DELETE FROM feed_follows
USING feeds
WHERE feed_follows.feed_id = feeds.id
  AND feed_follows.user_id = $1
  AND feeds.url = $2;
