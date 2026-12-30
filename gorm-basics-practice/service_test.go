package blog

import (
	"context"
	"errors"
	"sync"
	"testing"

	"gorm.io/gorm"
)

func seedUserPost(t *testing.T, db *gorm.DB) (User, Post) {
	t.Helper()
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	post := Post{Title: "t", Content: "c", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatalf("create post: %v", err)
	}
	return user, post
}

func loadPost(t *testing.T, db *gorm.DB, id uint) Post {
	t.Helper()
	var post Post
	if err := db.First(&post, id).Error; err != nil {
		t.Fatalf("load post %d: %v", id, err)
	}
	return post
}

func loadUser(t *testing.T, db *gorm.DB, id uint) User {
	t.Helper()
	var user User
	if err := db.First(&user, id).Error; err != nil {
		t.Fatalf("load user %d: %v", id, err)
	}
	return user
}

func TestServiceCreateCommentUpdatesStatusAndCount(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	user, post := seedUserPost(t, db)

	if got := loadPost(t, db, post.ID); got.CommentStatus != noCommentStatus || got.CommentCount != 0 {
		t.Fatalf("initial post: got status %q count %d, want %q count 0", got.CommentStatus, got.CommentCount, noCommentStatus)
	}
	if _, err := svc.CreateComment(ctx, post.ID, "first"); err != nil {
		t.Fatalf("create comment: %v", err)
	}
	got := loadPost(t, db, post.ID)
	if got.CommentStatus != hasCommentStatus || got.CommentCount != 1 {
		t.Fatalf("after create comment: got status %q count %d, want %q count 1", got.CommentStatus, got.CommentCount, hasCommentStatus)
	}
	if loadUser(t, db, user.ID).PostCount != 1 {
		t.Fatalf("user %d post_count: got %d, want 1", user.ID, loadUser(t, db, user.ID).PostCount)
	}
}

func TestDeleteCommentIdiomsKeepPostStatusAndCount(t *testing.T) {
	cases := []struct {
		name   string
		delete func(db *gorm.DB, postID uint, commentIDs []uint) error
	}{
		{
			name: "struct with primary key",
			delete: func(db *gorm.DB, _ uint, ids []uint) error {
				return db.Delete(&Comment{ID: ids[0]}).Error
			},
		},
		{
			name: "model with id condition",
			delete: func(db *gorm.DB, _ uint, ids []uint) error {
				return db.Delete(&Comment{}, ids[0]).Error
			},
		},
		{
			name: "where id condition",
			delete: func(db *gorm.DB, _ uint, ids []uint) error {
				return db.Where("id = ?", ids[0]).Delete(&Comment{}).Error
			},
		},
		{
			name: "batch where post_id",
			delete: func(db *gorm.DB, postID uint, _ []uint) error {
				return db.Where("post_id = ?", postID).Delete(&Comment{}).Error
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t)
			_, post := seedUserPost(t, db)
			first := Comment{Content: "a", PostID: post.ID}
			second := Comment{Content: "b", PostID: post.ID}
			if err := db.Create(&first).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Create(&second).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Model(&post).Update("comment_status", hasCommentStatus).Error; err != nil {
				t.Fatal(err)
			}
			if tc.name == "batch where post_id" {
				if err := tc.delete(db, post.ID, []uint{first.ID, second.ID}); err != nil {
					t.Fatalf("batch delete: %v", err)
				}
				got := loadPost(t, db, post.ID)
				if got.CommentCount != 0 || got.CommentStatus != noCommentStatus {
					t.Fatalf("after batch delete: got count %d status %q, want count 0 status %q", got.CommentCount, got.CommentStatus, noCommentStatus)
				}
				return
			}
			if err := tc.delete(db, post.ID, []uint{first.ID, second.ID}); err != nil {
				t.Fatalf("delete one comment: %v", err)
			}
			mid := loadPost(t, db, post.ID)
			if mid.CommentCount != 1 || mid.CommentStatus != hasCommentStatus {
				t.Fatalf("after one delete: got count %d status %q, want count 1 status %q", mid.CommentCount, mid.CommentStatus, hasCommentStatus)
			}
			if err := db.Delete(&Comment{ID: second.ID}).Error; err != nil {
				t.Fatal(err)
			}
			got := loadPost(t, db, post.ID)
			if got.CommentCount != 0 || got.CommentStatus != noCommentStatus {
				t.Fatalf("after last delete: got count %d status %q, want count 0 status %q", got.CommentCount, got.CommentStatus, noCommentStatus)
			}
		})
	}
}

func TestDeletePostIdiomsDecrementPostCount(t *testing.T) {
	cases := []struct {
		name   string
		delete func(db *gorm.DB, userID uint, postIDs []uint) error
	}{
		{
			name: "struct with primary key",
			delete: func(db *gorm.DB, _ uint, ids []uint) error {
				return db.Delete(&Post{ID: ids[0]}).Error
			},
		},
		{
			name: "model with id condition",
			delete: func(db *gorm.DB, _ uint, ids []uint) error {
				return db.Delete(&Post{}, ids[0]).Error
			},
		},
		{
			name: "batch where user_id",
			delete: func(db *gorm.DB, userID uint, _ []uint) error {
				return db.Where("user_id = ?", userID).Delete(&Post{}).Error
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t)
			user := User{Name: "alice"}
			if err := db.Create(&user).Error; err != nil {
				t.Fatal(err)
			}
			first := Post{Title: "a", UserID: user.ID}
			second := Post{Title: "b", UserID: user.ID}
			if err := db.Create(&first).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Create(&second).Error; err != nil {
				t.Fatal(err)
			}
			if got := loadUser(t, db, user.ID).PostCount; got != 2 {
				t.Fatalf("initial post_count: got %d, want 2", got)
			}
			if tc.name == "batch where user_id" {
				if err := tc.delete(db, user.ID, []uint{first.ID, second.ID}); err != nil {
					t.Fatalf("batch delete: %v", err)
				}
			} else {
				if err := tc.delete(db, user.ID, []uint{first.ID, second.ID}); err != nil {
					t.Fatalf("delete one post: %v", err)
				}
				if got := loadUser(t, db, user.ID).PostCount; got != 1 {
					t.Fatalf("after one delete: got %d, want 1", got)
				}
				if err := db.Delete(&Post{ID: second.ID}).Error; err != nil {
					t.Fatal(err)
				}
			}
			if got := loadUser(t, db, user.ID).PostCount; got != 0 {
				t.Fatalf("after all deletes: got %d, want 0", got)
			}
		})
	}
}

func TestSoftDeleteExcludesRowsFromQueriesAndCounters(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	user, post := seedUserPost(t, db)
	first, err := svc.CreateComment(context.Background(), post.ID, "a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateComment(context.Background(), post.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if err := db.Delete(&Comment{ID: first.ID}).Error; err != nil {
		t.Fatalf("soft delete comment: %v", err)
	}
	got := loadPost(t, db, post.ID)
	if got.CommentCount != 1 || got.CommentStatus != hasCommentStatus {
		t.Fatalf("after soft delete comment: got count %d status %q, want count 1 status %q", got.CommentCount, got.CommentStatus, hasCommentStatus)
	}
	posts, err := svc.ListUserPosts(context.Background(), user.ID, Page{})
	if err != nil || len(posts) != 1 || len(posts[0].Comments) != 1 {
		t.Fatalf("list posts after soft delete: got %+v err %v, want 1 post with 1 comment", posts, err)
	}
	if err := svc.DeletePost(context.Background(), post.ID); err != nil {
		t.Fatalf("soft delete post: %v", err)
	}
	if _, err := svc.MostCommentedPost(context.Background()); !errors.Is(err, ErrNoPosts) {
		t.Fatalf("top post after soft delete: got %v, want %v", err, ErrNoPosts)
	}
	if got := loadUser(t, db, user.ID).PostCount; got != 0 {
		t.Fatalf("post_count after soft delete: got %d, want 0", got)
	}
}

func TestForeignKeyRejectsInvalidReferences(t *testing.T) {
	db := openTestDB(t)
	if err := db.Create(&Post{Title: "orphan", UserID: 999}).Error; err == nil {
		t.Fatal("create post with missing user: got nil error, want foreign key violation")
	}
	if err := db.Create(&Comment{Content: "orphan", PostID: 999}).Error; err == nil {
		t.Fatal("create comment with missing post: got nil error, want foreign key violation")
	}
	user, post := seedUserPost(t, db)
	if err := db.Create(&Comment{Content: "c", PostID: post.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Unscoped().Delete(&user).Error; err == nil {
		t.Fatal("hard delete user with post: got nil error, want RESTRICT violation")
	}
}

func TestServicePaginationAndContextCancellation(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	var ids []uint
	for i := 0; i < 5; i++ {
		post, err := svc.CreatePost(context.Background(), user.ID, "t", "c")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, post.ID)
	}
	for _, id := range ids {
		if _, err := svc.CreateComment(context.Background(), id, "c"); err != nil {
			t.Fatal(err)
		}
	}
	posts, err := svc.ListUserPosts(context.Background(), user.ID, Page{Limit: 2, Offset: 1})
	if err != nil {
		t.Fatalf("list page: %v", err)
	}
	if len(posts) != 2 || posts[0].ID != ids[3] || posts[1].ID != ids[2] {
		t.Fatalf("page limit 2 offset 1: got ids %v, want [%d %d]", []uint{posts[0].ID, posts[1].ID}, ids[3], ids[2])
	}
	if _, err := svc.ListUserPosts(context.Background(), user.ID, Page{Limit: maxPageLimit + 1}); !errors.Is(err, ErrInvalidPage) {
		t.Fatalf("oversized page: got %v, want %v", err, ErrInvalidPage)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := svc.ListUserPosts(ctx, user.ID, Page{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled context: got %v, want %v", err, context.Canceled)
	}
}

func TestLoadCommentsCapsPerParent(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		post, err := svc.CreatePost(context.Background(), user.ID, "t", "c")
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < 3; j++ {
			if _, err := svc.CreateComment(context.Background(), post.ID, "c"); err != nil {
				t.Fatal(err)
			}
		}
	}
	posts, err := svc.listUserPostsCapped(context.Background(), user.ID, 10, 0, 2)
	if err != nil {
		t.Fatalf("list with comment cap: %v", err)
	}
	if len(posts) != 2 || len(posts[0].Comments) != 2 || len(posts[1].Comments) != 2 {
		t.Fatalf("per-post comment cap 2: got %d posts with %d and %d comments, want 2 posts with 2 comments each",
			len(posts), len(posts[0].Comments), len(posts[1].Comments))
	}
	if posts[0].Comments[0].Content != "c" || posts[0].Comments[0].CreatedAt.IsZero() {
		t.Fatalf("comment fields after scan: got %+v, want content c and non-zero created_at", posts[0].Comments[0])
	}
}

func TestServiceErrorsAndTransactionRollback(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	ctx := context.Background()
	if _, err := svc.CreatePost(ctx, 999, "t", "c"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("create post with missing user: got %v, want %v", err, ErrUserNotFound)
	}
	if err := svc.DeleteComment(ctx, 999); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("delete missing comment: got %v, want %v", err, ErrCommentNotFound)
	}
	if err := svc.DeletePost(ctx, 999); !errors.Is(err, ErrPostNotFound) {
		t.Fatalf("delete missing post: got %v, want %v", err, ErrPostNotFound)
	}
	var count int64
	if err := db.Model(&Post{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("posts after failed writes: got %d, want 0", count)
	}
}

func TestServiceReadsDeriveStatusFromCommentCount(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	user, post := seedUserPost(t, db)
	// 直写评论走历史钩子，只递增 comment_count，不改 comment_status。
	if err := db.Create(&Comment{Content: "c", PostID: post.ID}).Error; err != nil {
		t.Fatal(err)
	}
	posts, err := svc.ListUserPosts(context.Background(), user.ID, Page{})
	if err != nil || len(posts) != 1 || posts[0].CommentStatus != hasCommentStatus {
		t.Fatalf("service list status: got %+v err %v, want %q", posts, err, hasCommentStatus)
	}
	top, err := svc.MostCommentedPost(context.Background())
	if err != nil || top.CommentStatus != hasCommentStatus {
		t.Fatalf("service top status: got %q err %v, want %q", top.CommentStatus, err, hasCommentStatus)
	}
}

func TestConcurrentCommentWritesKeepCountersConsistent(t *testing.T) {
	db := openTestDB(t)
	svc := NewBlogService(db)
	_, post := seedUserPost(t, db)
	ctx := context.Background()
	var wg sync.WaitGroup
	var ids []uint
	var mu sync.Mutex
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			comment, err := svc.CreateComment(ctx, post.ID, "c")
			if err != nil {
				t.Errorf("concurrent create comment: %v", err)
				return
			}
			mu.Lock()
			ids = append(ids, comment.ID)
			mu.Unlock()
		}()
	}
	wg.Wait()
	if got := loadPost(t, db, post.ID); got.CommentCount != 10 {
		t.Fatalf("after 10 concurrent creates: got count %d, want 10", got.CommentCount)
	}
	for _, id := range ids[:5] {
		wg.Add(1)
		go func(id uint) {
			defer wg.Done()
			if err := svc.DeleteComment(ctx, id); err != nil {
				t.Errorf("concurrent delete comment %d: %v", id, err)
			}
		}(id)
	}
	wg.Wait()
	if got := loadPost(t, db, post.ID); got.CommentCount != 5 || got.CommentStatus != hasCommentStatus {
		t.Fatalf("after 5 concurrent deletes: got count %d status %q, want count 5 status %q", got.CommentCount, got.CommentStatus, hasCommentStatus)
	}
	for _, id := range ids[5:] {
		if err := svc.DeleteComment(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if got := loadPost(t, db, post.ID); got.CommentCount != 0 || got.CommentStatus != noCommentStatus {
		t.Fatalf("after all deletes: got count %d status %q, want count 0 status %q", got.CommentCount, got.CommentStatus, noCommentStatus)
	}
}
