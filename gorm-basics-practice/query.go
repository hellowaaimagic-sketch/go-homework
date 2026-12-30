package blog

import "gorm.io/gorm"

func PostsByUser(db *gorm.DB, userID uint) ([]Post, error) {
	var posts []Post
	err := db.Preload("Comments").Where("user_id = ?", userID).Find(&posts).Error
	return posts, err
}

// PostWithMostComments 返回评论数最多的文章。数量相同时取 ID 较小的一篇，结果稳定。
func PostWithMostComments(db *gorm.DB) (Post, error) {
	var post Post
	err := db.Model(&Post{}).
		Select("posts.*").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id").
		Order("COUNT(comments.id) DESC, posts.id ASC").
		Limit(1).
		Find(&post).Error
	if err != nil {
		return Post{}, err
	}
	if post.ID == 0 {
		return Post{}, gorm.ErrRecordNotFound
	}
	return post, nil
}
