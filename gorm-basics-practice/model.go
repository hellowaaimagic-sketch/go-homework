package blog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

const (
	noCommentStatus  = "无评论"
	hasCommentStatus = "有评论"
)

var (
	ErrUserNotFound     = errors.New("user not found")
	ErrPostNotFound     = errors.New("post not found")
	ErrCommentNotFound  = errors.New("comment not found")
	ErrNoPosts          = errors.New("no posts")
	ErrInvalidPage      = errors.New("invalid page")
	ErrInvalidPostEdit  = errors.New("invalid post edit")
	ErrInvalidComment   = errors.New("invalid comment")
	ErrVersionConflict  = errors.New("post version conflict")
	ErrInvalidTagName   = errors.New("invalid tag name")
	ErrUserHasPosts     = errors.New("user still has live posts")
	ErrInvalidRetention = errors.New("invalid retention period")
)

// commentPostIDKey 与 postUserIDKey 保存本次删除影响到的父记录及行数，供 AfterDelete 原子回写。
const (
	commentPostIDKey = "comment_post_id"
	postUserIDKey    = "post_user_id"
)

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	PostCount int    `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Posts     []Post         `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

type Post struct {
	ID            uint   `gorm:"primaryKey"`
	Title         string `gorm:"not null"`
	Content       string
	UserID        uint   `gorm:"not null;index"`
	CommentStatus string `gorm:"default:无评论;not null"`
	CommentCount  int    `gorm:"not null;default:0"`
	Published     bool   `gorm:"not null;default:0"`
	// GORM 没有内置 gorm:"version" 乐观锁；版本比对与递增由 UpdatePostFields 显式完成。
	Version   int `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	Comments  []Comment      `gorm:"foreignKey:PostID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Tags      []Tag          `gorm:"many2many:post_tags;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type Comment struct {
	ID        uint `gorm:"primaryKey"`
	Content   string
	PostID    uint `gorm:"not null;index"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// Tag 与 Post 是多对多关系，通过 post_tags 中间表关联；name 唯一用于后台按名复用标签。
type Tag struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:32;not null;uniqueIndex"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
	Posts     []Post    `gorm:"many2many:post_tags"`
}

// AfterCreate 用表达式自增作者文章数，避免读改写丢掉并发增量；没有匹配作者时返回错误回滚文章创建。
func (p *Post) AfterCreate(tx *gorm.DB) error {
	result := tx.Session(&gorm.Session{NewDB: true}).Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

// BeforeDelete 按实际删除条件解析受影响的用户，使只带主键或批量删除也能递减计数。
func (p *Post) BeforeDelete(tx *gorm.DB) error {
	affected, err := affectedParents(tx, &Post{}, p.ID, "user_id")
	if err != nil {
		return err
	}
	tx.Statement.Set(postUserIDKey, affected)
	return nil
}

// AfterDelete 原子递减受影响用户的文章数，post_count 守卫防止并发删除把它减成负数。
func (p *Post) AfterDelete(tx *gorm.DB) error {
	affected, ok := parentCounts(tx, postUserIDKey)
	if !ok {
		return nil
	}
	db := tx.Session(&gorm.Session{NewDB: true})
	for userID, delta := range affected {
		if userID == 0 || delta <= 0 {
			continue
		}
		result := db.Model(&User{}).Where("id = ? AND post_count >= ?", userID, delta).
			UpdateColumn("post_count", gorm.Expr("post_count - ?", delta))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			tx.Logger.Warn(context.Background(),
				fmt.Sprintf("post_count drift: user %d has fewer than %d posts", userID, delta))
		}
	}
	return nil
}

// AfterCreate 原子递增文章评论数。历史契约要求直接 db.Create 评论时不改 comment_status，
// 业务写入口 BlogService 会另行同步状态，读取时也按 comment_count 推导。
func (c *Comment) AfterCreate(tx *gorm.DB) error {
	result := tx.Session(&gorm.Session{NewDB: true}).Model(&Post{}).
		Where("id = ?", c.PostID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + ?", 1))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrPostNotFound
	}
	return nil
}

// BeforeDelete 按实际删除条件解析待删评论所属文章及条数，避免依赖调用方传入 PostID。
func (c *Comment) BeforeDelete(tx *gorm.DB) error {
	affected, err := affectedParents(tx, &Comment{}, c.ID, "post_id")
	if err != nil {
		return err
	}
	tx.Statement.Set(commentPostIDKey, affected)
	return nil
}

// AfterDelete 用一条 UPDATE 同时递减评论数并推导状态，消除先 Count 再 Update 的竞态。
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	affected, ok := parentCounts(tx, commentPostIDKey)
	if !ok {
		return nil
	}
	db := tx.Session(&gorm.Session{NewDB: true})
	for postID, delta := range affected {
		if postID == 0 || delta <= 0 {
			continue
		}
		// CASE 表达式以旧值计算新计数，最后一条评论删除时同步把状态置回「无评论」。
		if err := db.Model(&Post{}).Where("id = ?", postID).UpdateColumns(map[string]any{
			"comment_count": gorm.Expr("CASE WHEN comment_count >= ? THEN comment_count - ? ELSE 0 END", delta, delta),
			"comment_status": gorm.Expr("CASE WHEN comment_count > ? THEN ? ELSE ? END",
				delta, hasCommentStatus, noCommentStatus),
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

// affectedParents 复用删除语句的 WHERE 条件，在执行删除前统计每个父记录将被删除的行数。
// 不叠加钩子接收者的 parentID：真实删除范围由主键与原 WHERE 决定，避免调用方传入过期父 ID 时少算。
func affectedParents(tx *gorm.DB, model any, id uint, column string) (map[uint]int64, error) {
	if column != "user_id" && column != "post_id" {
		return nil, fmt.Errorf("unsupported parent column %q", column)
	}
	db := tx.Session(&gorm.Session{NewDB: true}).Model(model)
	if id != 0 {
		db = db.Where("id = ?", id)
	}
	if where, ok := tx.Statement.Clauses["WHERE"]; ok && where.Expression != nil {
		db = db.Clauses(where.Expression)
	}
	var rows []struct {
		ParentID uint
		Cnt      int64
	}
	if err := db.Select(column + " AS parent_id, COUNT(*) AS cnt").
		Group(column).Scan(&rows).Error; err != nil {
		return nil, err
	}
	affected := make(map[uint]int64, len(rows))
	for _, row := range rows {
		affected[row.ParentID] = row.Cnt
	}
	return affected, nil
}

func parentCounts(tx *gorm.DB, key string) (map[uint]int64, bool) {
	v, ok := tx.Get(key)
	if !ok {
		return nil, false
	}
	affected, ok := v.(map[uint]int64)
	return affected, ok
}
