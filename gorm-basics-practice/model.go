package blog

import "gorm.io/gorm"

const noCommentStatus = "无评论"

// commentPostIDKey 存在当前删除语句上。按主键删除时，传入的 Comment 往往只有 ID，没有 PostID。
const commentPostIDKey = "comment_post_id"

type User struct {
	ID        uint `gorm:"primaryKey"`
	Name      string
	PostCount int
	Posts     []Post `gorm:"foreignKey:UserID"`
}

type Post struct {
	ID            uint `gorm:"primaryKey"`
	Title         string
	Content       string
	UserID        uint
	CommentStatus string    `gorm:"default:无评论"`
	Comments      []Comment `gorm:"foreignKey:PostID"`
}

type Comment struct {
	ID      uint `gorm:"primaryKey"`
	Content string
	PostID  uint
}

// AfterCreate 在文章写入后把作者的文章数加一。用表达式更新，避免先读再写丢掉并发增量。
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).Error
}

// BeforeDelete 记下评论所属文章。后续 AfterDelete 要按这个文章统计剩余评论。
func (c *Comment) BeforeDelete(tx *gorm.DB) error {
	postID := c.PostID
	if postID == 0 && c.ID != 0 {
		var existing Comment
		err := tx.Session(&gorm.Session{NewDB: true}).
			Select("post_id").
			First(&existing, c.ID).Error
		if err != nil {
			return err
		}
		postID = existing.PostID
	}
	tx.Statement.Set(commentPostIDKey, postID)
	return nil
}

// AfterDelete 在评论删光后把文章标成「无评论」。还有评论时不改状态。
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	postID, ok := commentPostID(tx)
	if !ok || postID == 0 {
		return nil
	}
	db := tx.Session(&gorm.Session{NewDB: true})
	var count int64
	if err := db.Model(&Comment{}).Where("post_id = ?", postID).Count(&count).Error; err != nil {
		return err
	}
	if count != 0 {
		return nil
	}
	return db.Model(&Post{}).Where("id = ?", postID).
		Update("comment_status", noCommentStatus).Error
}

func commentPostID(tx *gorm.DB) (uint, bool) {
	v, ok := tx.Get(commentPostIDKey)
	if !ok {
		return 0, false
	}
	postID, ok := v.(uint)
	return postID, ok
}
