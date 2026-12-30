package blog

import (
	"testing"

	"gorm.io/gorm"
)

func TestMigrateIsIdempotentAndCreatesIndexesAndConstraints(t *testing.T) {
	db := openTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	var versions []string
	if err := db.Table("schema_migrations").Pluck("version", &versions).Error; err != nil {
		t.Fatalf("list schema versions: %v", err)
	}
	if len(versions) != 3 || versions[0] != "001" || versions[1] != "002" || versions[2] != "003" {
		t.Fatalf("schema versions: got %v, want [001 002 003]", versions)
	}
	for _, tc := range []struct {
		model any
		index string
	}{
		{&Post{}, "idx_posts_user_id"},
		{&Post{}, "idx_posts_comment_count_id"},
		{&Comment{}, "idx_comments_post_id"},
		{&Post{}, "idx_posts_deleted_at"},
		{&Comment{}, "idx_comments_deleted_at"},
		{&Post{}, "idx_posts_published_deleted_id"},
		{&Post{}, "idx_posts_user_deleted_id"},
		{&Post{}, "idx_posts_live_top"},
		{&Comment{}, "idx_comments_live_by_post"},
	} {
		if ok := db.Migrator().HasIndex(tc.model, tc.index); !ok {
			t.Errorf("index %s on %T: got false, want true", tc.index, tc.model)
		}
	}
	for _, column := range []string{"comment_count", "comment_status", "created_at", "updated_at", "deleted_at"} {
		if ok := db.Migrator().HasColumn(&Post{}, column); !ok {
			t.Errorf("posts column %s: got false, want true", column)
		}
	}
	var fks []struct {
		Table    string `gorm:"column:table"`
		OnDelete string `gorm:"column:on_delete"`
	}
	if err := db.Raw(`PRAGMA foreign_key_list(comments)`).Scan(&fks).Error; err != nil {
		t.Fatalf("scan foreign_key_list: %v", err)
	}
	if len(fks) != 1 || fks[0].Table != "posts" || fks[0].OnDelete != "RESTRICT" {
		t.Fatalf("comments foreign keys: got %+v, want posts RESTRICT", fks)
	}
	if !db.Migrator().HasColumn("schema_migrations", "checksum") {
		t.Error("schema_migrations.checksum: got false, want true")
	}
	var triggerCount int64
	if err := db.Raw(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name IN ?`,
		[]string{"trg_users_validate_insert", "trg_posts_validate_insert", "trg_comments_validate_insert",
			"trg_tags_validate_insert", "posts_ai", "posts_ad", "posts_au"}).Scan(&triggerCount).Error; err != nil {
		t.Fatal(err)
	}
	if triggerCount != 7 {
		t.Fatalf("production triggers: got %d, want 7", triggerCount)
	}
	var ftsTables []string
	if err := db.Raw(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'posts_fts'`).
		Scan(&ftsTables).Error; err != nil {
		t.Fatal(err)
	}
	if len(ftsTables) != 1 {
		t.Fatalf("posts_fts table: got %v, want [posts_fts]", ftsTables)
	}
}

func TestMigrateMatchesModelSchema(t *testing.T) {
	db := openTestDB(t)
	types, err := db.Migrator().ColumnTypes(&Post{})
	if err != nil {
		t.Fatalf("column types: %v", err)
	}
	byName := make(map[string]gorm.ColumnType, len(types))
	for _, col := range types {
		byName[col.Name()] = col
	}
	for _, name := range []string{"title", "user_id", "comment_status", "comment_count"} {
		col, ok := byName[name]
		if !ok {
			t.Fatalf("posts column %s: missing", name)
		}
		nullable, ok := col.Nullable()
		if !ok {
			t.Fatalf("posts.%s nullable: unavailable", name)
		}
		if nullable {
			t.Errorf("posts.%s nullable: got true, want false", name)
		}
	}
}

func TestRollbackAndReapplyMigration(t *testing.T) {
	db := openTestDB(t)
	// 第一次回滚撤销 003：生产索引、校验触发器、FTS 与 checksum 列被移除，001/002 仍在。
	if err := Rollback(db); err != nil {
		t.Fatalf("rollback 003: %v", err)
	}
	var names []string
	if err := db.Raw(`SELECT name FROM sqlite_master WHERE type IN ('table', 'index', 'trigger')
		AND name IN ?`, []string{"posts_fts", "posts_ai", "trg_posts_validate_insert",
		"idx_posts_published_deleted_id", "idx_comments_live_by_post"}).Scan(&names).Error; err != nil {
		t.Fatal(err)
	}
	if len(names) != 0 {
		t.Fatalf("production objects after rollback 003: got %v, want empty", names)
	}
	if db.Migrator().HasColumn("schema_migrations", "checksum") {
		t.Error("schema_migrations.checksum after rollback 003: got true, want false")
	}
	for _, table := range []string{"users", "posts", "comments", "tags", "post_tags"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("table %s after rollback 003: got false, want true", table)
		}
	}
	if !db.Migrator().HasColumn(&Post{}, "version") {
		t.Error("posts.version after rollback 003: got false, want true")
	}

	// 第二次回滚撤销 002：只撤销标签与乐观锁相关改动，001 的表仍在。
	if err := Rollback(db); err != nil {
		t.Fatalf("rollback 002: %v", err)
	}
	for _, table := range []string{"tags", "post_tags"} {
		if db.Migrator().HasTable(table) {
			t.Errorf("table %s after rollback 002: got true, want false", table)
		}
	}
	if db.Migrator().HasColumn(&Post{}, "version") {
		t.Error("posts.version after rollback 002: got true, want false")
	}
	for _, table := range []string{"users", "posts", "comments"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("table %s after rollback 002: got false, want true", table)
		}
	}
	// 第三次回滚撤销 001：回到空库。
	if err := Rollback(db); err != nil {
		t.Fatalf("rollback 001: %v", err)
	}
	for _, table := range []string{"users", "posts", "comments"} {
		if db.Migrator().HasTable(table) {
			t.Errorf("table %s after rollback 001: got true, want false", table)
		}
	}
	var versions []string
	if err := db.Table("schema_migrations").Pluck("version", &versions).Error; err != nil {
		t.Fatalf("list schema versions: %v", err)
	}
	if len(versions) != 0 {
		t.Fatalf("schema versions after rollback: got %v, want empty", versions)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}
	for _, table := range []string{"users", "posts", "comments", "tags", "post_tags", "posts_fts"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("table %s after reapply: got false, want true", table)
		}
	}
	if !db.Migrator().HasColumn(&Post{}, "version") || !db.Migrator().HasColumn(&Post{}, "published") {
		t.Error("posts columns after reapply: missing version or published")
	}
}
