package blog

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultPageLimit   = 20
	maxPageLimit       = 100
	maxCommentsPerPost = 100
)

// PostFilter 描述公开文章列表的搜索、时间范围、标签与分页条件。
type PostFilter struct {
	Keyword string
	From    *time.Time
	To      *time.Time
	Tag     string
	Page    Page
}

// MonthlyStat 是按月聚合的文章与评论统计结果，映射到自定义结构体（用 Scan 而非 Find）。
type MonthlyStat struct {
	Month        string `gorm:"column:month"`
	PostCount    int64  `gorm:"column:post_count"`
	CommentCount int64  `gorm:"column:comment_count"`
}

// postStore 是 service 层依赖的存储抽象，By 方法均接收 context 以便超时与取消。
type postStore interface {
	WithTx(ctx context.Context, fn func(postStore) error) error
	FindUser(ctx context.Context, id uint) (User, error)
	FindPost(ctx context.Context, id uint) (Post, error)
	FindPostForWrite(ctx context.Context, id uint) (Post, error)
	FindPostUnscoped(ctx context.Context, id uint) (Post, error)
	FindComment(ctx context.Context, id uint) (Comment, error)
	CreatePost(ctx context.Context, post *Post) error
	CreatePostWithTags(ctx context.Context, post *Post) error
	SavePost(ctx context.Context, post *Post) (int64, error)
	UpdatePostFields(ctx context.Context, postID uint, expectedVersion int, fields map[string]any, columns []string) (int64, error)
	DeletePost(ctx context.Context, post *Post) error
	DeleteUser(ctx context.Context, user *User) error
	RestorePost(ctx context.Context, post *Post) error
	ExpiredDeletedPosts(ctx context.Context, cutoff time.Time) ([]Post, error)
	ExpiredDeletedUsers(ctx context.Context, cutoff time.Time) ([]User, error)
	HardDeleteCommentsOfPost(ctx context.Context, postID uint) error
	HardDeletePost(ctx context.Context, postID uint) error
	HardDeleteUser(ctx context.Context, userID uint) error
	CountLivePostsOfUser(ctx context.Context, userID uint) (int64, error)
	CreateComment(ctx context.Context, comment *Comment) error
	DeleteComment(ctx context.Context, comment *Comment) error
	ListPostsByUser(ctx context.Context, userID uint, limit, offset int) ([]Post, error)
	SearchPosts(ctx context.Context, filter PostFilter, paginate bool) ([]Post, int64, error)
	ListDeletedPosts(ctx context.Context, userID uint, limit, offset int) ([]Post, error)
	LoadComments(ctx context.Context, posts []Post, limitPerPost int) error
	TopPost(ctx context.Context) (Post, error)
	MonthlyStats(ctx context.Context, year int) ([]MonthlyStat, error)
	FirstOrCreateTag(ctx context.Context, name string) (Tag, error)
	ReplacePostTags(ctx context.Context, post *Post, tags []Tag) error
	AppendPostTags(ctx context.Context, post *Post, tags []Tag) error
	DeletePostTags(ctx context.Context, post *Post, tags []Tag) error
	ClearPostTags(ctx context.Context, post *Post) error
	CountPostTags(ctx context.Context, post *Post) (int64, error)
	FindPostTags(ctx context.Context, post *Post) ([]Tag, error)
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
	if err := r.db.WithContext(ctx).Preload(clause.Associations).First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Post{}, ErrPostNotFound
		}
		return Post{}, err
	}
	return post, nil
}

// FindPostForWrite 供编辑、发布、删除等写路径使用，不预加载评论，避免无界读取。
func (r *repository) FindPostForWrite(ctx context.Context, id uint) (Post, error) {
	var post Post
	if err := r.db.WithContext(ctx).First(&post, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Post{}, ErrPostNotFound
		}
		return Post{}, err
	}
	return post, nil
}

// FindPostUnscoped 供回收站读取已软删除的文章，普通查询会自动过滤 deleted_at。
func (r *repository) FindPostUnscoped(ctx context.Context, id uint) (Post, error) {
	var post Post
	if err := r.db.WithContext(ctx).Unscoped().First(&post, id).Error; err != nil {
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
	return r.db.WithContext(ctx).Omit("Comments", "Tags").Create(post).Error
}

// CreatePostWithTags 用 FullSaveAssociations 在一次 Create 中保存文章及其标签；
// 已有主键的标签由 GORM 走 upsert，避免重新插入触发 uniqueIndex 冲突。
func (r *repository) CreatePostWithTags(ctx context.Context, post *Post) error {
	return r.db.WithContext(ctx).
		Session(&gorm.Session{FullSaveAssociations: true}).
		Omit("Comments").Create(post).Error
}

// SavePost 全量保存编辑后的文章（含零值字段），用 version 作乐观锁守卫。
// 调用方需先把 post.Version 递增到目标版本，RowsAffected 为 0 表示版本冲突。
func (r *repository) SavePost(ctx context.Context, post *Post) (int64, error) {
	result := r.db.WithContext(ctx).Model(post).
		Where("version = ?", post.Version-1).
		Omit("Comments", "Tags").Save(post)
	return result.RowsAffected, result.Error
}

// UpdatePostFields 用显式 WHERE version = ? 与 version + 1 实现乐观锁。
// GORM 没有内置 gorm:"version" 标签的自动版本控制，因此这里不依赖隐式行为。
func (r *repository) UpdatePostFields(ctx context.Context, postID uint, expectedVersion int, fields map[string]any, columns []string) (int64, error) {
	updates := make(map[string]any, len(fields)+1)
	for k, v := range fields {
		updates[k] = v
	}
	updates["version"] = gorm.Expr("version + ?", 1)
	if len(columns) > 0 {
		columns = append(append([]string(nil), columns...), "version")
	}
	db := r.db.WithContext(ctx).Model(&Post{}).
		Where("id = ? AND version = ?", postID, expectedVersion)
	if len(columns) > 0 {
		db = db.Select(columns)
	}
	result := db.Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *repository) DeletePost(ctx context.Context, post *Post) error {
	return r.db.WithContext(ctx).Delete(post).Error
}

// RestorePost 清除 deleted_at、递增 version 避免 ABA，并补回作者的文章计数。
func (r *repository) RestorePost(ctx context.Context, post *Post) error {
	if err := r.db.WithContext(ctx).Unscoped().Model(post).UpdateColumns(map[string]any{
		"deleted_at": nil,
		"version":    gorm.Expr("version + ?", 1),
	}).Error; err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", post.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).Error
}

func (r *repository) DeleteUser(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

// ExpiredDeletedPosts 查询超过保留期、可彻底清除的软删除文章。
func (r *repository) ExpiredDeletedPosts(ctx context.Context, cutoff time.Time) ([]Post, error) {
	var posts []Post
	err := r.db.WithContext(ctx).Unscoped().Model(&Post{}).
		Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).
		Order("id ASC").Find(&posts).Error
	return posts, err
}

func (r *repository) ExpiredDeletedUsers(ctx context.Context, cutoff time.Time) ([]User, error) {
	var users []User
	err := r.db.WithContext(ctx).Unscoped().Model(&User{}).
		Where("deleted_at IS NOT NULL AND deleted_at < ?", cutoff).
		Order("id ASC").Find(&users).Error
	return users, err
}

// HardDelete* 跳过 GORM 钩子：回收站清理属于物理清除，不应再回写计数器。
func (r *repository) HardDeleteCommentsOfPost(ctx context.Context, postID uint) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{SkipHooks: true}).Unscoped().
		Where("post_id = ?", postID).Delete(&Comment{}).Error
}

func (r *repository) HardDeletePost(ctx context.Context, postID uint) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{SkipHooks: true}).Unscoped().
		Where("id = ?", postID).Delete(&Post{}).Error
}

func (r *repository) HardDeleteUser(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Session(&gorm.Session{SkipHooks: true}).Unscoped().
		Where("id = ?", userID).Delete(&User{}).Error
}

func (r *repository) CountLivePostsOfUser(ctx context.Context, userID uint) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Post{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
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
		Preload("Tags", orderTagsByName).
		Find(&posts).Error
	return posts, err
}

// searchScopes 把公开文章过滤条件抽成可复用的 Scope；Count 与 Find 分别构造查询，避免分页条件污染总数。
func searchScopes(filter PostFilter) []func(*gorm.DB) *gorm.DB {
	return []func(*gorm.DB) *gorm.DB{
		scopePublished,
		scopeKeyword(filter.Keyword),
		scopeWrittenBetween(filter.From, filter.To),
		scopeTag(filter.Tag),
	}
}

func (r *repository) SearchPosts(ctx context.Context, filter PostFilter, paginate bool) ([]Post, int64, error) {
	page, err := filter.Page.normalize()
	if err != nil {
		return nil, 0, err
	}
	var total int64
	if err := r.db.WithContext(ctx).Model(&Post{}).
		Scopes(searchScopes(filter)...).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	q := r.db.WithContext(ctx).Model(&Post{}).Scopes(searchScopes(filter)...)
	if paginate {
		q = q.Scopes(scopePage(page))
	}
	var posts []Post
	if err := q.Preload("Tags", orderTagsByName).
		Order("posts.id DESC").Find(&posts).Error; err != nil {
		return nil, 0, err
	}
	return posts, total, nil
}

func (r *repository) ListDeletedPosts(ctx context.Context, userID uint, limit, offset int) ([]Post, error) {
	var posts []Post
	err := r.db.WithContext(ctx).Unscoped().Model(&Post{}).
		Where("deleted_at IS NOT NULL AND user_id = ?", userID).
		Order("deleted_at DESC").Limit(limit).Offset(offset).Find(&posts).Error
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

// MonthlyStats 按 LEFT JOIN + GROUP BY 聚合指定年份已发布文章的月度发文与评论数。
func (r *repository) MonthlyStats(ctx context.Context, year int) ([]MonthlyStat, error) {
	var rows []MonthlyStat
	err := r.db.WithContext(ctx).Table("posts").
		Select(`strftime('%Y-%m', posts.created_at) AS month,
			COUNT(DISTINCT posts.id) AS post_count,
			COUNT(comments.id) AS comment_count`).
		Joins("LEFT JOIN comments ON comments.post_id = posts.id AND comments.deleted_at IS NULL").
		Where("posts.deleted_at IS NULL AND posts.published = ? AND posts.created_at >= ? AND posts.created_at < ?",
			true, fmt.Sprintf("%04d-01-01", year), fmt.Sprintf("%04d-01-01", year+1)).
		Group("month").Order("month ASC").Scan(&rows).Error
	return rows, err
}

func (r *repository) FirstOrCreateTag(ctx context.Context, name string) (Tag, error) {
	// 用结构体条件，FirstOrCreate 新建时才会把 name 填入 tag 再插入。
	tag := Tag{Name: name}
	err := r.db.WithContext(ctx).Where(&Tag{Name: name}).FirstOrCreate(&tag).Error
	return tag, err
}

func (r *repository) ReplacePostTags(ctx context.Context, post *Post, tags []Tag) error {
	return r.db.WithContext(ctx).Model(post).Association("Tags").Replace(tags)
}

func (r *repository) AppendPostTags(ctx context.Context, post *Post, tags []Tag) error {
	return r.db.WithContext(ctx).Model(post).Association("Tags").Append(tags)
}

func (r *repository) DeletePostTags(ctx context.Context, post *Post, tags []Tag) error {
	return r.db.WithContext(ctx).Model(post).Association("Tags").Delete(tags)
}

func (r *repository) ClearPostTags(ctx context.Context, post *Post) error {
	return r.db.WithContext(ctx).Model(post).Association("Tags").Clear()
}

func (r *repository) CountPostTags(ctx context.Context, post *Post) (int64, error) {
	assoc := r.db.WithContext(ctx).Model(post).Association("Tags")
	return assoc.Count(), assoc.DB.Error
}

func (r *repository) FindPostTags(ctx context.Context, post *Post) ([]Tag, error) {
	var tags []Tag
	err := r.db.WithContext(ctx).Model(post).Association("Tags").Find(&tags)
	return tags, err
}

func scopePublished(db *gorm.DB) *gorm.DB {
	return db.Where("posts.published = ?", true)
}

// scopeKeyword 优先用 FTS5 检索纯 ASCII 长词，其余（中文、短词、含标点）回退转义 LIKE。
func scopeKeyword(keyword string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		kw := strings.TrimSpace(keyword)
		if kw == "" {
			return db
		}
		if match, ok := ftsPhrase(kw); ok {
			return db.Where("posts.id IN (SELECT post_id FROM posts_fts WHERE posts_fts MATCH ?)", match)
		}
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(kw)
		pattern := "%" + escaped + "%"
		return db.Where(`(posts.title LIKE ? ESCAPE '\' OR posts.content LIKE ? ESCAPE '\')`, pattern, pattern)
	}
}

func ftsPhrase(kw string) (string, bool) {
	if len(kw) < 2 {
		return "", false
	}
	for _, r := range kw {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return "", false
		}
	}
	return `"` + kw + `"`, true
}

// scopeWrittenBetween 按发布时间区间筛选；两端同时提供时使用 BETWEEN。
func scopeWrittenBetween(from, to *time.Time) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if from != nil && to != nil {
			return db.Where("posts.created_at BETWEEN ? AND ?", *from, *to)
		}
		if from != nil {
			return db.Where("posts.created_at >= ?", *from)
		}
		if to != nil {
			return db.Where("posts.created_at <= ?", *to)
		}
		return db
	}
}

// scopeTag 用 EXISTS 按标签名筛选，避免 JOIN 造成文章重复。
func scopeTag(name string) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		name = strings.TrimSpace(name)
		if name == "" {
			return db
		}
		return db.Where(`EXISTS (
			SELECT 1 FROM post_tags pt JOIN tags t ON t.id = pt.tag_id
			WHERE pt.post_id = posts.id AND t.name = ?)`, name)
	}
}

func scopePage(page Page) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(page.Limit).Offset(page.Offset)
	}
}

func orderTagsByName(db *gorm.DB) *gorm.DB {
	return db.Order("name ASC")
}
