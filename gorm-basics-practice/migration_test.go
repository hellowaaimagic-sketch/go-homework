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
	if len(versions) != 1 || versions[0] != "001" {
		t.Fatalf("schema versions: got %v, want [001]", versions)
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
	if err := Rollback(db); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	for _, table := range []string{"users", "posts", "comments"} {
		if db.Migrator().HasTable(table) {
			t.Errorf("table %s after rollback: got true, want false", table)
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
	for _, table := range []string{"users", "posts", "comments"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("table %s after reapply: got false, want true", table)
		}
	}
}
