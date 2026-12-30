package blog

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// Page 约束列表查询的返回规模，防止一次请求拉回整张表。
type Page struct {
	Limit  int
	Offset int
}

func (p Page) normalize() (Page, error) {
	if p.Limit == 0 && p.Offset == 0 {
		return Page{Limit: defaultPageLimit}, nil
	}
	if p.Limit < 0 || p.Offset < 0 || p.Limit > maxPageLimit {
		return Page{}, ErrInvalidPage
	}
	if p.Limit == 0 {
		p.Limit = defaultPageLimit
	}
	return p, nil
}

type BlogService struct {
	store postStore
}

func NewBlogService(db *gorm.DB) *BlogService {
	return NewBlogServiceWithStore(newRepository(db))
}

func NewBlogServiceWithStore(store postStore) *BlogService {
	return &BlogService{store: store}
}

func (s *BlogService) CreatePost(ctx context.Context, userID uint, title, content string) (Post, error) {
	var post Post
	err := s.store.WithTx(ctx, func(tx postStore) error {
		if _, err := tx.FindUser(ctx, userID); err != nil {
			return err
		}
		post = Post{Title: title, Content: content, UserID: userID}
		return tx.CreatePost(ctx, &post)
	})
	if err != nil {
		return Post{}, fmt.Errorf("create post: %w", err)
	}
	return post, nil
}

func (s *BlogService) DeletePost(ctx context.Context, postID uint) error {
	return s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPost(ctx, postID)
		if err != nil {
			return err
		}
		return tx.DeletePost(ctx, &post)
	})
}

func (s *BlogService) CreateComment(ctx context.Context, postID uint, content string) (Comment, error) {
	var comment Comment
	err := s.store.WithTx(ctx, func(tx postStore) error {
		if _, err := tx.FindPost(ctx, postID); err != nil {
			return err
		}
		comment = Comment{Content: content, PostID: postID}
		return tx.CreateComment(ctx, &comment)
	})
	if err != nil {
		return Comment{}, fmt.Errorf("create comment: %w", err)
	}
	return comment, nil
}

func (s *BlogService) DeleteComment(ctx context.Context, commentID uint) error {
	return s.store.WithTx(ctx, func(tx postStore) error {
		comment, err := tx.FindComment(ctx, commentID)
		if err != nil {
			return err
		}
		return tx.DeleteComment(ctx, &comment)
	})
}

func (s *BlogService) ListUserPosts(ctx context.Context, userID uint, page Page) ([]Post, error) {
	page, err := page.normalize()
	if err != nil {
		return nil, err
	}
	return s.listUserPostsCapped(ctx, userID, page.Limit, page.Offset, maxCommentsPerPost)
}

func (s *BlogService) MostCommentedPost(ctx context.Context) (Post, error) {
	post, err := s.store.TopPost(ctx)
	if err != nil {
		return Post{}, fmt.Errorf("most commented post: %w", err)
	}
	deriveStatus(&post)
	return post, nil
}

func (s *BlogService) listUserPostsCapped(ctx context.Context, userID uint, limit, offset, commentsPerPost int) ([]Post, error) {
	posts, err := s.store.ListPostsByUser(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list posts by user %d: %w", userID, err)
	}
	if err := s.store.LoadComments(ctx, posts, commentsPerPost); err != nil {
		return nil, fmt.Errorf("load comments: %w", err)
	}
	for i := range posts {
		deriveStatus(&posts[i])
	}
	return posts, nil
}

// deriveStatus 让业务读取结果始终由权威计数推导状态，兼容历史直写留下的旧 comment_status。
func deriveStatus(post *Post) {
	if post.CommentCount > 0 {
		post.CommentStatus = hasCommentStatus
	} else {
		post.CommentStatus = noCommentStatus
	}
}
