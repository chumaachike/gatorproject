-- name: CreatePost :one
INSERT INTO posts (id, url, description, feed_id, title, published_at) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetPostsForUser :many
SELECT p.*  FROM posts p JOIN feeds f ON p.feed_id = f.id WHERE f.user_id =$1 ORDER BY P.published_at DESC LIMIT $2; 
