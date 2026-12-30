package blog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func TestMain(m *testing.M) {
	// .env 只用于本地开发；不存在或出错时继续用进程环境变量。
	_ = godotenv.Load()
	os.Exit(m.Run())
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	// 内存库按连接隔离。限制为 1 条连接，避免连接池再开一条空库。
	name := strings.ReplaceAll(t.Name(), "/", "_")
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", name)
	if dir := os.Getenv("BLOG_TEST_DB_DIR"); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
		dsn = filepath.Join(dir, name+".db")
		// 文件保留供查看，但每次运行前清掉旧数据，避免影响断言。
		if err := os.Remove(dsn); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("remove old db %s: %v", dsn, err)
		}
		t.Logf("sqlite file: %s", dsn)
	}
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestMigrateCreatesTables(t *testing.T) {
	db := openTestDB(t)
	var names []string
	err := db.Raw(`SELECT name FROM sqlite_master WHERE type = 'table' AND name IN ?`,
		[]string{"users", "posts", "comments"}).Scan(&names).Error
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	if len(names) != 3 {
		t.Fatalf("tables: got %v, want users, posts, comments", names)
	}
}

func TestUserHasManyPostsAndComments(t *testing.T) {
	db := openTestDB(t)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	post := Post{Title: "hello", Content: "body", UserID: user.ID}
	if err := db.Create(&post).Error; err != nil {
		t.Fatalf("create post: %v", err)
	}
	comment := Comment{Content: "nice", PostID: post.ID}
	if err := db.Create(&comment).Error; err != nil {
		t.Fatalf("create comment: %v", err)
	}

	var got User
	err := db.Preload("Posts.Comments").First(&got, user.ID).Error
	if err != nil {
		t.Fatalf("load user %d: %v", user.ID, err)
	}
	if len(got.Posts) != 1 || got.Posts[0].Title != "hello" {
		t.Fatalf("user %d posts: got %+v, want title hello", user.ID, got.Posts)
	}
	if len(got.Posts[0].Comments) != 1 || got.Posts[0].Comments[0].Content != "nice" {
		t.Fatalf("post %d comments: got %+v, want content nice", post.ID, got.Posts[0].Comments)
	}
	if got.Posts[0].CommentStatus != noCommentStatus {
		t.Fatalf("post %d comment status: got %q, want %q", post.ID, got.Posts[0].CommentStatus, noCommentStatus)
	}
}

func TestPostsByUserIncludesComments(t *testing.T) {
	db := openTestDB(t)
	alice := User{Name: "alice"}
	bob := User{Name: "bob"}
	if err := db.Create(&alice).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bob).Error; err != nil {
		t.Fatal(err)
	}
	alicePost := Post{Title: "alice-post", Content: "a", UserID: alice.ID}
	bobPost := Post{Title: "bob-post", Content: "b", UserID: bob.ID}
	if err := db.Create(&alicePost).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&bobPost).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&Comment{Content: "c1", PostID: alicePost.ID}).Error; err != nil {
		t.Fatal(err)
	}

	posts, err := PostsByUser(db, alice.ID)
	if err != nil {
		t.Fatalf("PostsByUser(%d): %v", alice.ID, err)
	}
	if len(posts) != 1 || posts[0].Title != "alice-post" {
		t.Fatalf("user %d posts: got %+v, want alice-post", alice.ID, posts)
	}
	if len(posts[0].Comments) != 1 || posts[0].Comments[0].Content != "c1" {
		t.Fatalf("post %d comments: got %+v, want c1", posts[0].ID, posts[0].Comments)
	}
}

func TestPostWithMostComments(t *testing.T) {
	db := openTestDB(t)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	few := Post{Title: "few", Content: "a", UserID: user.ID}
	many := Post{Title: "many", Content: "b", UserID: user.ID}
	if err := db.Create(&few).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&many).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]Comment{
		{Content: "1", PostID: few.ID},
		{Content: "2", PostID: many.ID},
		{Content: "3", PostID: many.ID},
	}).Error; err != nil {
		t.Fatal(err)
	}

	got, err := PostWithMostComments(db)
	if err != nil {
		t.Fatalf("PostWithMostComments: %v", err)
	}
	if got.ID != many.ID {
		t.Fatalf("most comments: got id %d title %q, want id %d title %q", got.ID, got.Title, many.ID, many.Title)
	}
}

func TestPostWithMostCommentsTieUsesSmallerID(t *testing.T) {
	db := openTestDB(t)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	first := Post{Title: "first", Content: "a", UserID: user.ID}
	second := Post{Title: "second", Content: "b", UserID: user.ID}
	if err := db.Create(&first).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&second).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&[]Comment{
		{Content: "1", PostID: first.ID},
		{Content: "2", PostID: second.ID},
	}).Error; err != nil {
		t.Fatal(err)
	}

	got, err := PostWithMostComments(db)
	if err != nil {
		t.Fatalf("PostWithMostComments: %v", err)
	}
	if got.ID != first.ID {
		t.Fatalf("tie: got id %d, want smaller id %d", got.ID, first.ID)
	}
}

func TestPostWithMostCommentsEmpty(t *testing.T) {
	db := openTestDB(t)
	_, err := PostWithMostComments(db)
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("empty posts: got %v, want %v", err, gorm.ErrRecordNotFound)
	}
}

func TestCreatePostIncrementsUserPostCount(t *testing.T) {
	db := openTestDB(t)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"p1", "p2"} {
		if err := db.Create(&Post{Title: title, Content: "c", UserID: user.ID}).Error; err != nil {
			t.Fatalf("create %s: %v", title, err)
		}
	}
	var got User
	if err := db.First(&got, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.PostCount != 2 {
		t.Fatalf("user %d post count after 2 posts: got %d, want 2", user.ID, got.PostCount)
	}
}

func TestDeleteLastCommentMarksPost(t *testing.T) {
	db := openTestDB(t)
	user := User{Name: "alice"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	post := Post{Title: "t", Content: "c", UserID: user.ID, CommentStatus: "有评论"}
	if err := db.Create(&post).Error; err != nil {
		t.Fatal(err)
	}
	keep := Comment{Content: "keep", PostID: post.ID}
	drop := Comment{Content: "drop", PostID: post.ID}
	if err := db.Create(&keep).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&drop).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&post).Update("comment_status", "有评论").Error; err != nil {
		t.Fatal(err)
	}

	// 只带主键删除，钩子需要自己查出 PostID。
	if err := db.Delete(&Comment{ID: drop.ID}).Error; err != nil {
		t.Fatalf("delete comment %d: %v", drop.ID, err)
	}
	var mid Post
	if err := db.First(&mid, post.ID).Error; err != nil {
		t.Fatal(err)
	}
	if mid.CommentStatus != "有评论" {
		t.Fatalf("post %d after one comment remains: got %q, want %q", post.ID, mid.CommentStatus, "有评论")
	}

	if err := db.Delete(&Comment{ID: keep.ID}).Error; err != nil {
		t.Fatalf("delete comment %d: %v", keep.ID, err)
	}
	var got Post
	if err := db.First(&got, post.ID).Error; err != nil {
		t.Fatal(err)
	}
	if got.CommentStatus != noCommentStatus {
		t.Fatalf("post %d after last comment: got %q, want %q", post.ID, got.CommentStatus, noCommentStatus)
	}
}
