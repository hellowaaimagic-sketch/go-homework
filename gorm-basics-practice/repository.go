package blog

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

const (
	defaultPageLimit   = 20
	maxPageLimit       = 100
	maxCommentsPerPost = 100
)

// postStore 是 service 层依赖的存储抽象，By 方法均接收 context 以便超时与取消。
type postStore interface {
	WithTx(ctx context.Context, fn func(postStore) error) error
	FindUser(ctx context.Context, id uint) (User, error)
	FindPost(ctx context.Context, id uint) (Post, error)
	FindComment(ctx context.Context, id uint) (Comment, error)
	CreatePost(ctx context.Context, post *Post) error
	DeletePost(ctx context.Context, post *Post) error
	CreateComment(ctx context.Context, comment *Comment) error
	DeleteComment(ctx context.Context, comment *Comment) error
	ListPostsByUser(ctx context.Context, userID uint, limit, offset int) ([]Post, error)
	LoadComments(ctx context.Context, posts []Post, limitPerPost int) error
	TopPost(ctx context.Context) (Post, error)
}

type repository struct {
	db *gorm.DB
}

func newRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

func (r *repository) WithTx(ctx context.Context, fn func(postStore) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(newRepository(tx))
	})
}

func (r *repository) FindUser(ctx context.Context, id uint) (User, error) {
	var user User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrUserNotFound
		}
		return User{}, err
	}
	return user, nil
}

func (r *repository) FindPost(ctx context.Context, id uint) (Post, error) {
	var post Post
	if err := r.db.WithContext(ctx).First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Post{}, ErrPostNotFound
		}
		return Post{}, err
	}
	return post, nil
}

func (r *repository) FindComment(ctx context.Context, id uint) (Comment, error) {
	var comment Comment
	if err := r.db.WithContext(ctx).First(&comment, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Comment{}, ErrCommentNotFound
		}
		return Comment{}, err
	}
	return comment, nil
}

func (r *repository) CreatePost(ctx context.Context, post *Post) error {
	return r.db.WithContext(ctx).Create(post).Error
}

func (r *repository) DeletePost(ctx context.Context, post *Post) error {
	return r.db.WithContext(ctx).Delete(post).Error
}

func (r *repository) CreateComment(ctx context.Context, comment *Comment) error {
	if err := r.db.WithContext(ctx).Create(comment).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&Post{}).Where("id = ?", comment.PostID).
		UpdateColumn("comment_status", hasCommentStatus).Error
}

func (r *repository) DeleteComment(ctx context.Context, comment *Comment) error {
	return r.db.WithContext(ctx).Delete(comment).Error
}

func (r *repository) ListPostsByUser(ctx context.Context, userID uint, limit, offset int) ([]Post, error) {
	var posts []Post
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("posts.id DESC").
		Limit(limit).Offset(offset).
		Find(&posts).Error
	return posts, err
}

// LoadComments 用窗口函数按文章限制评论条数；GORM Preload 的 Limit 会跨所有父记录全局生效，故单独查询。
func (r *repository) LoadComments(ctx context.Context, posts []Post, limitPerPost int) error {
	if len(posts) == 0 {
		return nil
	}
	ids := make([]uint, len(posts))
	for i := range posts {
		ids[i] = posts[i].ID
	}
	var rows []Comment
	var err error
	if limitPerPost > 0 {
		err = r.db.WithContext(ctx).Raw(`
			SELECT ranked.* FROM (
				SELECT c.*, ROW_NUMBER() OVER (PARTITION BY c.post_id ORDER BY c.id ASC) AS rn
				FROM comments c
				WHERE c.post_id IN ? AND c.deleted_at IS NULL
			) AS ranked WHERE ranked.rn <= ? ORDER BY ranked.post_id, ranked.id`, ids, limitPerPost).Scan(&rows).Error
	} else {
		err = r.db.WithContext(ctx).Model(&Comment{}).
			Where("post_id IN ?", ids).Order("post_id, id").Find(&rows).Error
	}
	if err != nil {
		return err
	}
	byPost := make(map[uint][]Comment, len(posts))
	for _, comment := range rows {
		byPost[comment.PostID] = append(byPost[comment.PostID], comment)
	}
	for i := range posts {
		posts[i].Comments = byPost[posts[i].ID]
	}
	return nil
}

// TopPost 直接按冗余计数索引取第一名，避免 GROUP BY 全表扫描与非标准 GROUP BY 语义。
func (r *repository) TopPost(ctx context.Context) (Post, error) {
	var post Post
	result := r.db.WithContext(ctx).Model(&Post{}).
		Order("comment_count DESC, id ASC").
		Limit(1).Find(&post)
	if result.Error != nil {
		return Post{}, result.Error
	}
	if result.RowsAffected == 0 {
		return Post{}, ErrNoPosts
	}
	return post, nil
}
