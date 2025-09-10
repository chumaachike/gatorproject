-- +goose up
CREATE TRIGGER set_timestamp_posts
BEFORE UPDATE ON posts
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER set_timestamp_feeds
BEFORE UPDATE ON feeds
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER set_timestamp_feed_follows
BEFORE UPDATE ON feed_follows
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- +goose down
DROP TRIGGER IF EXISTS set_timestamp_posts ON posts;
DROP TRIGGER IF EXISTS set_timestamp_feeds ON feeds;
DROP TRIGGER IF EXISTS set_timestamp_feed_follows ON feed_follows;

