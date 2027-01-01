package blog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
)

func ptr[T any](v T) *T { return &v }

func TestEditPostUsesUpdatesSelectAndOptimisticLock(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	_, post := seedUserPost(t, db)
	if post.Version != 0 {
		t.Fatalf("initial version: got %d, want 0", post.Version)
	}

	if _, err := svc.EditPost(ctx, post.ID, 0, PostEdit{}); !errors.Is(err, ErrInvalidPostEdit) {
		t.Fatalf("empty edit: got %v, want %v", err, ErrInvalidPostEdit)
	}
	if _, err := svc.EditPost(ctx, post.ID, 0, PostEdit{Title: ptr("  ")}); !errors.Is(err, ErrInvalidPostEdit) {
		t.Fatalf("blank title edit: got %v, want %v", err, ErrInvalidPostEdit)
	}

	updated, err := svc.EditPost(ctx, post.ID, 0, PostEdit{Title: ptr("  new title  "), Published: ptr(true)})
	if err != nil {
		t.Fatalf("edit post: %v", err)
	}
	if updated.Title != "new title" || updated.Content != "c" || !updated.Published || updated.Version != 1 {
		t.Fatalf("after edit: got %+v, want trimmed title, unchanged content, published, version 1", updated)
	}
	if _, err := svc.EditPost(ctx, post.ID, 0, PostEdit{Content: ptr("stale write")}); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale version edit: got %v, want %v", err, ErrVersionConflict)
	}
	if got := loadPost(t, db, post.ID); got.Content != "c" || got.Version != 1 {
		t.Fatalf("after conflict: got %+v, want content c and version 1", got)
	}
	// 空字符串正文是合法的部分更新，指针字段可显式置零。
	updated, err = svc.EditPost(ctx, post.ID, 1, PostEdit{Content: ptr("")})
	if err != nil || updated.Content != "" || updated.Title != "new title" || updated.Version != 2 {
		t.Fatalf("clear content edit: got %+v err %v", updated, err)
	}
}

func TestReplacePostContentUsesSaveAndKeepsVersionGuard(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	_, post := seedUserPost(t, db)

	got, err := svc.ReplacePostContent(ctx, post.ID, 0, "replaced", "")
	if err != nil {
		t.Fatalf("replace post: %v", err)
	}
	if got.Title != "replaced" || got.Content != "" || got.Version != 1 {
		t.Fatalf("after save: got %+v, want replaced title, empty content, version 1", got)
	}
	if _, err := svc.ReplacePostContent(ctx, post.ID, 0, "stale", "x"); !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("stale replace: got %v, want %v", err, ErrVersionConflict)
	}
	if _, err := svc.ReplacePostContent(ctx, post.ID, 1, " ", "x"); !errors.Is(err, ErrInvalidPostEdit) {
		t.Fatalf("blank title replace: got %v, want %v", err, ErrInvalidPostEdit)
	}
}

func TestPublishPostUpdatesOnlySelectedField(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	_, post := seedUserPost(t, db)

	got, err := svc.PublishPost(ctx, post.ID, 0, true)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if !got.Published || got.Title != "t" || got.Content != "c" || got.Version != 1 {
		t.Fatalf("after publish: got %+v, want published with untouched title/content", got)
	}
	got, err = svc.PublishPost(ctx, post.ID, 1, false)
	if err != nil || got.Published || got.Version != 2 {
		t.Fatalf("unpublish: got %+v err %v", got, err)
	}
}

func TestCreatePostWithTagsAndAssociationAPI(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}

	post, err := svc.CreatePostWithTags(ctx, user.ID, "go gorm", "notes", []string{" Go ", "orm", "Go"})
	if err != nil {
		t.Fatalf("create post with tags: %v", err)
	}
	tags, err := svc.ListPostTags(ctx, post.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 2 || tags[0].Name != "Go" || tags[1].Name != "orm" {
		t.Fatalf("initial tags: got %+v, want [Go orm]", tags)
	}
	if count, err := svc.CountPostTags(ctx, post.ID); err != nil || count != 2 {
		t.Fatalf("count tags: got %d err %v, want 2", count, err)
	}

	// 复用已有标签并新增一个，再由 Replace 覆盖。
	if _, err := svc.AddPostTags(ctx, post.ID, []string{"Go", "database"}); err != nil {
		t.Fatalf("append tags: %v", err)
	}
	tags, err = svc.ListPostTags(ctx, post.ID)
	if err != nil || len(tags) != 3 {
		t.Fatalf("after append: got %+v err %v, want 3 tags", tags, err)
	}
	if _, err := svc.SetPostTags(ctx, post.ID, []string{"database", "tips"}); err != nil {
		t.Fatalf("replace tags: %v", err)
	}
	tags, err = svc.ListPostTags(ctx, post.ID)
	if err != nil || len(tags) != 2 || tags[0].Name != "database" || tags[1].Name != "tips" {
		t.Fatalf("after replace: got %+v err %v, want [database tips]", tags, err)
	}
	if _, err := svc.RemovePostTags(ctx, post.ID, []string{"database"}); err != nil {
		t.Fatalf("delete tag: %v", err)
	}
	tags, err = svc.ListPostTags(ctx, post.ID)
	if err != nil || len(tags) != 1 || tags[0].Name != "tips" {
		t.Fatalf("after remove: got %+v err %v, want [tips]", tags, err)
	}
	if err := svc.ClearPostTags(ctx, post.ID); err != nil {
		t.Fatalf("clear tags: %v", err)
	}
	if count, err := svc.CountPostTags(ctx, post.ID); err != nil || count != 0 {
		t.Fatalf("after clear: got %d err %v, want 0", count, err)
	}
	// tags.name 的唯一索引保证同名标签在库里只有一条。
	var tagCount int64
	if err := db.Model(&Tag{}).Count(&tagCount).Error; err != nil {
		t.Fatal(err)
	}
	if tagCount != 4 {
		t.Fatalf("tag rows: got %d, want 4 (Go, orm, database, tips)", tagCount)
	}
	if _, err := svc.CreatePostWithTags(ctx, user.ID, "bad", "c", []string{" "}); !errors.Is(err, ErrInvalidTagName) {
		t.Fatalf("blank tag: got %v, want %v", err, ErrInvalidTagName)
	}
}

func TestListPublicPostsScopesSearchAndPagination(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	old := time.Date(2024, 3, 1, 10, 0, 0, 0, time.UTC)
	recent := time.Date(2024, 6, 1, 10, 0, 0, 0, time.UTC)

	specs := []struct {
		title, content, tag string
		published           bool
		createdAt           time.Time
	}{
		{"GORM 入门", "基础 CRUD", "Go", true, old},
		{"事务详解", "乐观锁与 Scopes", "Go", true, recent},
		{"草稿待写", "GORM 关键词", "Draft", false, recent},
		{"百分号测试", "100% 命中", "Go", true, recent},
	}
	var ids []uint
	for _, spec := range specs {
		post, err := svc.CreatePostWithTags(ctx, user.ID, spec.title, spec.content, []string{spec.tag})
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&Post{}).Where("id = ?", post.ID).
			Updates(map[string]any{"published": spec.published, "created_at": spec.createdAt}).Error; err != nil {
			t.Fatal(err)
		}
		ids = append(ids, post.ID)
	}

	// 默认只看已发布文章，总数 3，标签按名称升序预加载。
	posts, total, err := svc.ListPublicPosts(ctx, PostFilter{Page: Page{Limit: 10}})
	if err != nil {
		t.Fatal(err)
	}
	if total != 3 || len(posts) != 3 {
		t.Fatalf("public posts: got total %d len %d, want 3", total, len(posts))
	}
	for _, p := range posts {
		if !p.Published {
			t.Fatalf("draft %d leaked into public list", p.ID)
		}
		if len(p.Tags) != 1 || p.Tags[0].Name == "" {
			t.Fatalf("post %d tags not preloaded: %+v", p.ID, p.Tags)
		}
	}

	// LIKE 关键词匹配标题或正文，且转义 % 通配符。
	posts, total, err = svc.ListPublicPosts(ctx, PostFilter{Keyword: "GORM", Page: Page{Limit: 10}})
	if err != nil || total != 1 || len(posts) != 1 || posts[0].ID != ids[0] {
		t.Fatalf("keyword GORM: got total %d posts %+v err %v, want only %d", total, posts, err, ids[0])
	}
	posts, total, err = svc.ListPublicPosts(ctx, PostFilter{Keyword: "100%", Page: Page{Limit: 10}})
	if err != nil || total != 1 || posts[0].ID != ids[3] {
		t.Fatalf("escaped LIKE keyword: got total %d posts %+v err %v", total, posts, err)
	}

	// BETWEEN 时间区间与按标签筛选。
	from := old.Add(-time.Hour)
	to := old.Add(time.Hour)
	posts, total, err = svc.ListPublicPosts(ctx, PostFilter{From: &from, To: &to, Tag: "Go", Page: Page{Limit: 10}})
	if err != nil || total != 1 || posts[0].ID != ids[0] {
		t.Fatalf("between+tag: got total %d posts %+v err %v", total, posts, err)
	}

	// 分页：总数仍为 3，第二页只返回 1 条。
	posts, total, err = svc.ListPublicPosts(ctx, PostFilter{Page: Page{Limit: 2, Offset: 2}})
	if err != nil || total != 3 || len(posts) != 1 {
		t.Fatalf("second page: got total %d len %d err %v, want total 3 len 1", total, len(posts), err)
	}
	if _, _, err := svc.ListPublicPosts(ctx, PostFilter{Page: Page{Limit: maxPageLimit + 1}}); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("invalid page: got %v, want %v", err, ErrInvalidPage)
	}
}

func TestRecycleBinRestoreAndHardDeleteRestriction(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user, post := seedUserPost(t, db)
	if _, err := svc.CreateComment(ctx, post.ID, "keep"); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeletePost(ctx, post.ID); err != nil {
		t.Fatal(err)
	}
	if got := loadUser(t, db, user.ID).PostCount; got != 0 {
		t.Fatalf("post_count after delete: got %d, want 0", got)
	}
	deleted, err := svc.ListDeletedPosts(ctx, user.ID, Page{})
	if err != nil || len(deleted) != 1 || deleted[0].ID != post.ID || !deleted[0].DeletedAt.Valid {
		t.Fatalf("deleted posts: got %+v err %v", deleted, err)
	}
	var hidden Post
	if err := db.First(&hidden, post.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("soft deleted post in normal query: got %v, want %v", err, gorm.ErrRecordNotFound)
	}

	restored, err := svc.RestorePost(ctx, post.ID)
	if err != nil {
		t.Fatalf("restore post: %v", err)
	}
	if restored.ID != post.ID || restored.DeletedAt.Valid {
		t.Fatalf("restored post: got %+v", restored)
	}
	if got := loadUser(t, db, user.ID).PostCount; got != 1 {
		t.Fatalf("post_count after restore: got %d, want 1", got)
	}
	if _, err := svc.RestorePost(ctx, post.ID); !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("restore non-deleted post: got %v, want %v", err, ErrPostNotFound)
	}
	// 存在评论时，RESTRICT 外键阻止硬删除，防止绕过钩子。
	if err := db.Unscoped().Delete(&post).Error; err == nil {
		t.Fatal("hard delete post with comments: got nil error, want RESTRICT violation")
	}
}

func TestMonthlyPostStatsAggregatesJoinedCounts(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	makePost := func(title string, published bool, createdAt time.Time) Post {
		t.Helper()
		post, err := svc.CreatePost(ctx, user.ID, title, "c")
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Model(&Post{}).Where("id = ?", post.ID).
			Updates(map[string]any{"published": published, "created_at": createdAt}).Error; err != nil {
			t.Fatal(err)
		}
		return post
	}
	jan := time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC)
	feb := time.Date(2024, 2, 10, 0, 0, 0, 0, time.UTC)
	p1 := makePost("jan-1", true, jan)
	p2 := makePost("jan-2", true, jan)
	_ = makePost("jan-draft", false, jan)
	p3 := makePost("feb-1", true, feb)
	for _, postID := range []uint{p1.ID, p1.ID, p2.ID, p3.ID} {
		if _, err := svc.CreateComment(ctx, postID, "c"); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.DeletePost(ctx, p3.ID); err != nil {
		t.Fatal(err)
	}

	rows, err := svc.MonthlyPostStats(ctx, 2024)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Month != "2024-01" || rows[0].PostCount != 2 || rows[0].CommentCount != 3 {
		t.Fatalf("monthly stats: got %+v, want [2024-01 post_count=2 comment_count=3]", rows)
	}
}

func TestConcurrentPostEditsOnlyOneWins(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	_, post := seedUserPost(t, db)

	var wg sync.WaitGroup
	var wins int
	var mu sync.Mutex
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.EditPost(ctx, post.ID, 0, PostEdit{Title: ptr(strings.Repeat("x", i+1))})
			if err == nil {
				mu.Lock()
				wins++
				mu.Unlock()
			} else if !errors.Is(err, ErrVersionConflict) {
				t.Errorf("concurrent edit unexpected error: %v", err)
			}
		}(i)
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("concurrent edits from version 0: got %d winners, want 1", wins)
	}
	if got := loadPost(t, db, post.ID); got.Version != 1 {
		t.Fatalf("version after concurrent edits: got %d, want 1", got.Version)
	}
}

func TestProductionTriggersRejectInvalidData(t *testing.T) {
	db := openTestDB(t)
	if err := db.Create(&User{Name: "   "}).Error; err == nil {
		t.Error("blank user name: want trigger rejection")
	}
	if err := db.Create(&User{Name: strings.Repeat("a", 65)}).Error; err == nil {
		t.Error("overlong user name: want trigger rejection")
	}
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Post{Title: "   ", UserID: user.ID}).Error; err == nil {
		t.Error("blank post title: want trigger rejection")
	}
	if err := db.Create(&Post{Title: strings.Repeat("a", 201), UserID: user.ID}).Error; err == nil {
		t.Error("overlong post title: want trigger rejection")
	}
	post := Post{Title: "valid", Content: "body", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Comment{Content: " ", PostID: post.ID}).Error; err == nil {
		t.Error("blank comment: want trigger rejection")
	}
	if err := db.Create(&Tag{Name: strings.Repeat("t", 33)}).Error; err == nil {
		t.Error("overlong tag name: want trigger rejection")
	}
	for _, tc := range []struct {
		column string
		value  any
	}{
		{"comment_count", -1},
		{"version", -1},
		{"comment_status", "bogus"},
		{"published", 2},
	} {
		if err := db.Model(&Post{}).Where("id = ?", post.ID).Update(tc.column, tc.value).Error; err == nil {
			t.Errorf("posts.%s = %v: want trigger rejection", tc.column, tc.value)
		}
	}
	if err := db.Model(&User{}).Where("id = ?", user.ID).Update("post_count", -1).Error; err == nil {
		t.Error("negative post_count: want trigger rejection")
	}
}

func TestMigrationChecksumRejectsTamperedRecord(t *testing.T) {
	db := openTestDB(t)
	content, err := migrationFiles.ReadFile("migrations/003_production_hardening.sql")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	want := hex.EncodeToString(sum[:])
	var got string
	if err := db.Table("schema_migrations").Where("version = ?", "003").Pluck("checksum", &got).Error; err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("003 checksum: got %s, want %s", got, want)
	}
	if err := db.Table("schema_migrations").Where("version = ?", "003").
		Update("checksum", "tampered").Error; err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("tampered checksum: got %v, want checksum mismatch", err)
	}
}

func TestFTSKeywordSearchAndSoftDeleteSync(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	post, err := svc.CreatePost(ctx, user.ID, "gorm guide", "basics")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishPost(ctx, post.ID, 0, true); err != nil {
		t.Fatal(err)
	}
	cnPost, err := svc.CreatePost(ctx, user.ID, "基础教程", "中文内容")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PublishPost(ctx, cnPost.ID, 0, true); err != nil {
		t.Fatal(err)
	}

	posts, total, err := svc.ListPublicPosts(ctx, PostFilter{Keyword: "gorm"})
	if err != nil || total != 1 || posts[0].ID != post.ID {
		t.Fatalf("FTS keyword gorm: got total %d posts %+v err %v", total, posts, err)
	}
	// 中文关键词回退 LIKE。
	posts, total, err = svc.ListPublicPosts(ctx, PostFilter{Keyword: "基础"})
	if err != nil || total != 1 || posts[0].ID != cnPost.ID {
		t.Fatalf("LIKE keyword 基础: got total %d posts %+v err %v", total, posts, err)
	}
	// 编辑标题后 FTS 同步更新。
	if _, err := svc.EditPost(ctx, post.ID, 1, PostEdit{Title: ptr("database guide")}); err != nil {
		t.Fatal(err)
	}
	if _, total, err := svc.ListPublicPosts(ctx, PostFilter{Keyword: "gorm"}); err != nil || total != 0 {
		t.Fatalf("FTS after title edit: got total %d err %v, want 0", total, err)
	}
	// 恢复原标题后验证软删除与恢复的 FTS 同步。
	if _, err := svc.EditPost(ctx, post.ID, 2, PostEdit{Title: ptr("gorm guide")}); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeletePost(ctx, post.ID); err != nil {
		t.Fatal(err)
	}
	if _, total, err := svc.ListPublicPosts(ctx, PostFilter{Keyword: "gorm"}); err != nil || total != 0 {
		t.Fatalf("FTS after soft delete: got total %d err %v, want 0", total, err)
	}
	if _, err := svc.RestorePost(ctx, post.ID); err != nil {
		t.Fatal(err)
	}
	if _, total, err := svc.ListPublicPosts(ctx, PostFilter{Keyword: "gorm"}); err != nil || total != 1 {
		t.Fatalf("FTS after restore: got total %d err %v, want 1", total, err)
	}
}

func TestPurgeExpiredDeletedAndSoftDeleteUserGuard(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	post, err := svc.CreatePostWithTags(ctx, user.ID, "expired", "c", []string{"old"})
	if err != nil {
		t.Fatal(err)
	}
	comment, err := svc.CreateComment(ctx, post.ID, "c")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteComment(ctx, comment.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeletePost(ctx, post.ID); err != nil {
		t.Fatal(err)
	}
	// 未到保留期的数据不应被清除。
	if purged, err := svc.PurgeExpiredDeleted(ctx, 24*time.Hour); err != nil || purged != 0 {
		t.Fatalf("purge within retention: got %d err %v, want 0", purged, err)
	}
	stale := time.Now().Add(-48 * time.Hour)
	if err := db.Unscoped().Model(&Comment{}).Where("id = ?", comment.ID).
		Update("deleted_at", stale).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().Model(&Post{}).Where("id = ?", post.ID).
		Update("deleted_at", stale).Error; err != nil {
		t.Fatal(err)
	}
	if purged, err := svc.PurgeExpiredDeleted(ctx, 24*time.Hour); err != nil || purged != 1 {
		t.Fatalf("purge expired: got %d err %v, want 1", purged, err)
	}
	var count int64
	if err := db.Unscoped().Model(&Comment{}).Where("post_id = ?", post.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("comments after purge: got %d, want 0", count)
	}
	if err := db.Unscoped().First(&Post{}, post.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("post after purge: got %v, want ErrRecordNotFound", err)
	}
	if err := db.Table("post_tags").Where("post_id = ?", post.ID).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("post_tags after purge: got %d, want 0", count)
	}

	// 无未删文章的用户可软删除；过期后可彻底清除。
	if err := svc.SoftDeleteUser(ctx, user.ID); err != nil {
		t.Fatalf("soft delete user without posts: %v", err)
	}
	if err := db.Unscoped().Model(&User{}).Where("id = ?", user.ID).
		Update("deleted_at", stale).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.PurgeExpiredDeleted(ctx, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().First(&User{}, user.ID).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("user after purge: got %v, want ErrRecordNotFound", err)
	}

	// 存在未删文章时拒绝软删除用户，防止孤儿作者。
	owner := User{Name: "bob"}
	if err := db.Create(&owner).Error; err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreatePost(ctx, owner.ID, "live", "c"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SoftDeleteUser(ctx, owner.ID); !errors.Is(err, ErrUserHasPosts) {
		t.Fatalf("soft delete user with live posts: got %v, want %v", err, ErrUserHasPosts)
	}
	if _, err := svc.PurgeExpiredDeleted(ctx, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
}

func TestRestorePostIncrementsVersionAndStaleParentIDDeletion(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user, post := seedUserPost(t, db)
	if err := svc.DeletePost(ctx, post.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := svc.RestorePost(ctx, post.ID)
	if err != nil || restored.Version != 1 {
		t.Fatalf("restore version: got %d err %v, want 1", restored.Version, err)
	}
	// 传入过期 UserID 的删除不应导致 post_count 少减。
	if err := db.Delete(&Post{ID: post.ID, UserID: 999}).Error; err != nil {
		t.Fatal(err)
	}
	if got := loadUser(t, db, user.ID).PostCount; got != 0 {
		t.Fatalf("post_count after stale parentID delete: got %d, want 0", got)
	}
}

func TestOpenDBWithOptionsWALAndConcurrentMigrate(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "wal.db")
	db, err := OpenDBWithOptions(dsn, PoolOptions{MaxOpenConns: 4, WAL: true})
	if err != nil {
		t.Fatalf("open WAL db: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	var mode string
	if err := db.Raw("PRAGMA journal_mode").Scan(&mode).Error; err != nil {
		t.Fatal(err)
	}
	if mode != "wal" {
		t.Fatalf("journal_mode: got %q, want wal", mode)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := Migrate(db); err != nil {
				t.Errorf("concurrent migrate: %v", err)
			}
		}()
	}
	wg.Wait()
	var versions []string
	if err := db.Table("schema_migrations").Order("version").Pluck("version", &versions).Error; err != nil {
		t.Fatal(err)
	}
	if len(versions) != 3 {
		t.Fatalf("schema versions after concurrent migrate: got %v, want [001 002 003]", versions)
	}
}
