DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS tags;
DROP INDEX IF EXISTS idx_posts_published_created_at;
ALTER TABLE posts DROP COLUMN version;
ALTER TABLE posts DROP COLUMN published;
