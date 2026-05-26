-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeed :one
SELECT * FROM feeds WHERE url = $1 LIMIT 1;
VALUES (
    $1
);

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name AS user_name
FROM feeds
INNER JOIN users ON feeds.user_id = users.id;


-- name: MarkFeedFetched :exec
UPDATE feeds SET last_fetched_at = NOW(), updated_at = NOW() WHERE id = $1;
VALUES (
    $1
);

-- name: GetNextFeedToFetch :many
SELECT * 
FROM feeds 
WHERE last_fetched_at IS NULL OR last_fetched_at < updated_at - INTERVAL '1 hour' 
ORDER BY last_fetched_at NULLS FIRST, updated_at ASC LIMIT 1;