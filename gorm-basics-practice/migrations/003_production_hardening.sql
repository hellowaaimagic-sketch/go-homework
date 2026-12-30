ALTER TABLE schema_migrations ADD COLUMN checksum TEXT NOT NULL DEFAULT '';

CREATE TRIGGER IF NOT EXISTS trg_users_validate_insert
BEFORE INSERT ON users
BEGIN
    SELECT CASE
        WHEN TRIM(NEW.name) = '' OR LENGTH(NEW.name) > 64
            THEN RAISE(ABORT, 'users.name must be 1..64 non-blank characters')
        WHEN NEW.post_count < 0
            THEN RAISE(ABORT, 'users.post_count must be non-negative')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_users_validate_update
BEFORE UPDATE OF name, post_count ON users
BEGIN
    SELECT CASE
        WHEN TRIM(NEW.name) = '' OR LENGTH(NEW.name) > 64
            THEN RAISE(ABORT, 'users.name must be 1..64 non-blank characters')
        WHEN NEW.post_count < 0
            THEN RAISE(ABORT, 'users.post_count must be non-negative')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_posts_validate_insert
BEFORE INSERT ON posts
BEGIN
    SELECT CASE
        WHEN NEW.user_id <= 0
            THEN RAISE(ABORT, 'posts.user_id must be positive')
        WHEN TRIM(NEW.title) = '' OR LENGTH(NEW.title) > 200
            THEN RAISE(ABORT, 'posts.title must be 1..200 non-blank characters')
        WHEN LENGTH(COALESCE(NEW.content, '')) > 100000
            THEN RAISE(ABORT, 'posts.content too long')
        WHEN NEW.comment_status NOT IN ('无评论', '有评论')
            THEN RAISE(ABORT, 'invalid posts.comment_status')
        WHEN NEW.comment_count < 0 OR NEW.version < 0
            THEN RAISE(ABORT, 'posts counters must be non-negative')
        WHEN NEW.published NOT IN (0, 1)
            THEN RAISE(ABORT, 'invalid posts.published')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_posts_validate_update
BEFORE UPDATE OF user_id, title, content, comment_status, comment_count, version, published ON posts
BEGIN
    SELECT CASE
        WHEN NEW.user_id <= 0
            THEN RAISE(ABORT, 'posts.user_id must be positive')
        WHEN TRIM(NEW.title) = '' OR LENGTH(NEW.title) > 200
            THEN RAISE(ABORT, 'posts.title must be 1..200 non-blank characters')
        WHEN LENGTH(COALESCE(NEW.content, '')) > 100000
            THEN RAISE(ABORT, 'posts.content too long')
        WHEN NEW.comment_status NOT IN ('无评论', '有评论')
            THEN RAISE(ABORT, 'invalid posts.comment_status')
        WHEN NEW.comment_count < 0 OR NEW.version < 0
            THEN RAISE(ABORT, 'posts counters must be non-negative')
        WHEN NEW.published NOT IN (0, 1)
            THEN RAISE(ABORT, 'invalid posts.published')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_comments_validate_insert
BEFORE INSERT ON comments
BEGIN
    SELECT CASE
        WHEN NEW.post_id <= 0
            THEN RAISE(ABORT, 'comments.post_id must be positive')
        WHEN TRIM(COALESCE(NEW.content, '')) = '' OR LENGTH(NEW.content) > 10000
            THEN RAISE(ABORT, 'comments.content must be 1..10000 non-blank characters')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_comments_validate_update
BEFORE UPDATE OF post_id, content ON comments
BEGIN
    SELECT CASE
        WHEN NEW.post_id <= 0
            THEN RAISE(ABORT, 'comments.post_id must be positive')
        WHEN TRIM(COALESCE(NEW.content, '')) = '' OR LENGTH(NEW.content) > 10000
            THEN RAISE(ABORT, 'comments.content must be 1..10000 non-blank characters')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_tags_validate_insert
BEFORE INSERT ON tags
BEGIN
    SELECT CASE
        WHEN TRIM(NEW.name) = '' OR LENGTH(NEW.name) > 32
            THEN RAISE(ABORT, 'tags.name must be 1..32 non-blank characters')
    END;
END;

CREATE TRIGGER IF NOT EXISTS trg_tags_validate_update
BEFORE UPDATE OF name ON tags
BEGIN
    SELECT CASE
        WHEN TRIM(NEW.name) = '' OR LENGTH(NEW.name) > 32
            THEN RAISE(ABORT, 'tags.name must be 1..32 non-blank characters')
    END;
END;

CREATE INDEX IF NOT EXISTS idx_posts_published_deleted_id
    ON posts(published, deleted_at, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_user_deleted_id
    ON posts(user_id, deleted_at, id DESC);
CREATE INDEX IF NOT EXISTS idx_posts_live_top
    ON posts(deleted_at, comment_count DESC, id ASC);
CREATE INDEX IF NOT EXISTS idx_comments_live_by_post
    ON comments(post_id, deleted_at, id ASC);

CREATE VIRTUAL TABLE IF NOT EXISTS posts_fts USING fts5(
    title,
    content,
    post_id UNINDEXED,
    tokenize = 'unicode61'
);

INSERT INTO posts_fts(rowid, title, content, post_id)
SELECT id, title, content, id FROM posts WHERE deleted_at IS NULL;

CREATE TRIGGER IF NOT EXISTS posts_ai AFTER INSERT ON posts BEGIN
    INSERT INTO posts_fts(rowid, title, content, post_id) VALUES (new.id, new.title, new.content, new.id);
END;

CREATE TRIGGER IF NOT EXISTS posts_ad AFTER DELETE ON posts BEGIN
    DELETE FROM posts_fts WHERE rowid = old.id;
END;

CREATE TRIGGER IF NOT EXISTS posts_au AFTER UPDATE OF title, content, deleted_at ON posts BEGIN
    DELETE FROM posts_fts WHERE rowid = new.id;
    INSERT INTO posts_fts(rowid, title, content, post_id)
        SELECT new.id, new.title, new.content, new.id WHERE new.deleted_at IS NULL;
END;
