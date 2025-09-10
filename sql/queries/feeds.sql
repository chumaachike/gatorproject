-- name: CreateFeed :one
INSERT INTO feeds (name, url, user_id) VALUES ($1, $2, $3) RETURNING *;

-- name: GetUserFeeds :many
SELECT feeds.name as name,feeds.url, users.name::text as username FROM feeds LEFT JOIN users ON  feeds.user_id = users.id;

-- name: GetFeedByURL :one
SELECT * FROM feeds WHERE url = $1 LIMIT 1; 

-- name: MarkFeedFetched :exec
UPDATE feeds SET last_fetched_at=NOW(), updated_at=NOW() WHERE id=$1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at NULLS FIRST LIMIT 1;
