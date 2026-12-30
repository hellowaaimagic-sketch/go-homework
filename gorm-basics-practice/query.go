package blog

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

const maxLegacyPosts = 1000

// PostsByUser 保留题目签名；内部走带上限的 service 查询，避免无界结果集。
func PostsByUser(db *gorm.DB, userID uint) ([]Post, error) {
	return NewBlogService(db).listUserPostsCapped(context.Background(), userID, maxLegacyPosts, 0, 0)
}

// PostWithMostComments 保留题目签名；空表时仍返回 gorm.ErrRecordNotFound。
func PostWithMostComments(db *gorm.DB) (Post, error) {
	post, err := NewBlogService(db).MostCommentedPost(context.Background())
	if errors.Is(err, ErrNoPosts) {
		return Post{}, gorm.ErrRecordNotFound
	}
	return post, err
}
