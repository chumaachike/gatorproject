-- +goose Up
CREATE TABLE feed_follows (
	id SERIAL PRIMARY KEY,
	created_at TIMESTAMP NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
	user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	feed_id SERIAL NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
	CONSTRAINT unique_input UNIQUE(user_id, feed_id)
);

-- +goose Down
DROP TABLE feed_follows;
