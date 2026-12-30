package blog

import (
	"context"
	"fmt"
	"strings"
	"time"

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

// PostEdit 用于文章局部编辑：nil 表示不改，指针非 nil 时允许把 Content/Published 置零。
type PostEdit struct {
	Title     *string
	Content   *string
	Published *bool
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
	if err := validateTitle(title); err != nil {
		return Post{}, fmt.Errorf("create post: %w", err)
	}
	if err := validateContent(content); err != nil {
		return Post{}, fmt.Errorf("create post: %w", err)
	}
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

// CreatePostWithTags 创建文章时一并绑定标签；标签按名复用，不存在则创建。
func (s *BlogService) CreatePostWithTags(ctx context.Context, userID uint, title, content string, tagNames []string) (Post, error) {
	names, err := normalizeTagNames(tagNames)
	if err != nil {
		return Post{}, fmt.Errorf("create post with tags: %w", err)
	}
	if err := validateTitle(title); err != nil {
		return Post{}, fmt.Errorf("create post with tags: %w", err)
	}
	if err := validateContent(content); err != nil {
		return Post{}, fmt.Errorf("create post with tags: %w", err)
	}
	var post Post
	err = s.store.WithTx(ctx, func(tx postStore) error {
		if _, err := tx.FindUser(ctx, userID); err != nil {
			return err
		}
		tags, err := resolveTags(ctx, tx, names)
		if err != nil {
			return err
		}
		post = Post{Title: title, Content: content, UserID: userID, Tags: tags}
		return tx.CreatePostWithTags(ctx, &post)
	})
	if err != nil {
		return Post{}, fmt.Errorf("create post with tags: %w", err)
	}
	return post, nil
}

func (s *BlogService) DeletePost(ctx context.Context, postID uint) error {
	return s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		return tx.DeletePost(ctx, &post)
	})
}

func (s *BlogService) CreateComment(ctx context.Context, postID uint, content string) (Comment, error) {
	if err := validateComment(content); err != nil {
		return Comment{}, fmt.Errorf("create comment: %w", err)
	}
	var comment Comment
	err := s.store.WithTx(ctx, func(tx postStore) error {
		if _, err := tx.FindPostForWrite(ctx, postID); err != nil {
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

// ListPublicPosts 提供前台文章列表：只返回已发布文章，支持关键词、时间范围、标签筛选与分页。
func (s *BlogService) ListPublicPosts(ctx context.Context, filter PostFilter) ([]Post, int64, error) {
	page, err := filter.Page.normalize()
	if err != nil {
		return nil, 0, err
	}
	filter.Page = page
	posts, total, err := s.store.SearchPosts(ctx, filter, true)
	if err != nil {
		return nil, 0, fmt.Errorf("search posts: %w", err)
	}
	if err := s.store.LoadComments(ctx, posts, maxCommentsPerPost); err != nil {
		return nil, 0, fmt.Errorf("load comments: %w", err)
	}
	for i := range posts {
		deriveStatus(&posts[i])
	}
	return posts, total, nil
}

// EditPost 按字段局部更新文章，并用 expectedVersion 做乐观锁校验。
func (s *BlogService) EditPost(ctx context.Context, postID uint, expectedVersion int, edit PostEdit) (Post, error) {
	var updated Post
	err := s.store.WithTx(ctx, func(tx postStore) error {
		current, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		if current.Version != expectedVersion {
			return ErrVersionConflict
		}
		fields := make(map[string]any)
		var columns []string
		if edit.Title != nil {
			title := strings.TrimSpace(*edit.Title)
			if err := validateTitle(title); err != nil {
				return err
			}
			fields["title"] = title
			columns = append(columns, "title")
		}
		if edit.Content != nil {
			if err := validateContent(*edit.Content); err != nil {
				return err
			}
			fields["content"] = *edit.Content
			columns = append(columns, "content")
		}
		if edit.Published != nil {
			fields["published"] = *edit.Published
			columns = append(columns, "published")
		}
		if len(fields) == 0 {
			return ErrInvalidPostEdit
		}
		affected, err := tx.UpdatePostFields(ctx, postID, expectedVersion, fields, columns)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrVersionConflict
		}
		updated, err = tx.FindPostForWrite(ctx, postID)
		return err
	})
	if err != nil {
		return Post{}, fmt.Errorf("edit post %d: %w", postID, err)
	}
	return updated, nil
}

// ReplacePostContent 用 Save 全量替换标题与正文（允许把正文清空），同样受版本号保护。
func (s *BlogService) ReplacePostContent(ctx context.Context, postID uint, expectedVersion int, title, content string) (Post, error) {
	title = strings.TrimSpace(title)
	if err := validateTitle(title); err != nil {
		return Post{}, fmt.Errorf("replace post %d: %w", postID, err)
	}
	if err := validateContent(content); err != nil {
		return Post{}, fmt.Errorf("replace post %d: %w", postID, err)
	}
	var updated Post
	err := s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		if post.Version != expectedVersion {
			return ErrVersionConflict
		}
		post.Title = title
		post.Content = content
		post.Version++
		affected, err := tx.SavePost(ctx, &post)
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrVersionConflict
		}
		updated, err = tx.FindPostForWrite(ctx, postID)
		return err
	})
	if err != nil {
		return Post{}, fmt.Errorf("replace post %d: %w", postID, err)
	}
	return updated, nil
}

// PublishPost 用 Select + Updates 只改发布状态，避免触碰正文等字段。
func (s *BlogService) PublishPost(ctx context.Context, postID uint, expectedVersion int, published bool) (Post, error) {
	var updated Post
	err := s.store.WithTx(ctx, func(tx postStore) error {
		current, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		if current.Version != expectedVersion {
			return ErrVersionConflict
		}
		affected, err := tx.UpdatePostFields(ctx, postID, expectedVersion,
			map[string]any{"published": published}, []string{"published"})
		if err != nil {
			return err
		}
		if affected == 0 {
			return ErrVersionConflict
		}
		updated, err = tx.FindPostForWrite(ctx, postID)
		return err
	})
	if err != nil {
		return Post{}, fmt.Errorf("publish post %d: %w", postID, err)
	}
	return updated, nil
}

// SetPostTags 用 Association.Replace 覆盖文章标签（传入空切片即清空）。
func (s *BlogService) SetPostTags(ctx context.Context, postID uint, names []string) ([]Tag, error) {
	var tags []Tag
	err := s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		resolved, err := resolveTags(ctx, tx, names)
		if err != nil {
			return err
		}
		if err := tx.ReplacePostTags(ctx, &post, resolved); err != nil {
			return err
		}
		tags, err = tx.FindPostTags(ctx, &post)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("set post %d tags: %w", postID, err)
	}
	return tags, nil
}

// AddPostTags 用 Association.Append 追加标签。
func (s *BlogService) AddPostTags(ctx context.Context, postID uint, names []string) ([]Tag, error) {
	var tags []Tag
	err := s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		resolved, err := resolveTags(ctx, tx, names)
		if err != nil {
			return err
		}
		if len(resolved) > 0 {
			if err := tx.AppendPostTags(ctx, &post, resolved); err != nil {
				return err
			}
		}
		tags, err = tx.FindPostTags(ctx, &post)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("add post %d tags: %w", postID, err)
	}
	return tags, nil
}

// RemovePostTags 用 Association.Delete 解除部分标签绑定。
func (s *BlogService) RemovePostTags(ctx context.Context, postID uint, names []string) ([]Tag, error) {
	var tags []Tag
	err := s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		resolved, err := resolveTags(ctx, tx, names)
		if err != nil {
			return err
		}
		if len(resolved) > 0 {
			if err := tx.DeletePostTags(ctx, &post, resolved); err != nil {
				return err
			}
		}
		tags, err = tx.FindPostTags(ctx, &post)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("remove post %d tags: %w", postID, err)
	}
	return tags, nil
}

func (s *BlogService) ClearPostTags(ctx context.Context, postID uint) error {
	return s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostForWrite(ctx, postID)
		if err != nil {
			return err
		}
		return tx.ClearPostTags(ctx, &post)
	})
}

func (s *BlogService) ListPostTags(ctx context.Context, postID uint) ([]Tag, error) {
	post, err := s.store.FindPostForWrite(ctx, postID)
	if err != nil {
		return nil, fmt.Errorf("list post %d tags: %w", postID, err)
	}
	tags, err := s.store.FindPostTags(ctx, &post)
	if err != nil {
		return nil, fmt.Errorf("list post %d tags: %w", postID, err)
	}
	return tags, nil
}

func (s *BlogService) CountPostTags(ctx context.Context, postID uint) (int64, error) {
	post, err := s.store.FindPostForWrite(ctx, postID)
	if err != nil {
		return 0, fmt.Errorf("count post %d tags: %w", postID, err)
	}
	count, err := s.store.CountPostTags(ctx, &post)
	if err != nil {
		return 0, fmt.Errorf("count post %d tags: %w", postID, err)
	}
	return count, nil
}

// ListDeletedPosts 用 Unscoped 查询回收站中的文章。
func (s *BlogService) ListDeletedPosts(ctx context.Context, userID uint, page Page) ([]Post, error) {
	page, err := page.normalize()
	if err != nil {
		return nil, err
	}
	posts, err := s.store.ListDeletedPosts(ctx, userID, page.Limit, page.Offset)
	if err != nil {
		return nil, fmt.Errorf("list deleted posts: %w", err)
	}
	return posts, nil
}

// RestorePost 从回收站恢复文章，并补回作者的文章计数。
func (s *BlogService) RestorePost(ctx context.Context, postID uint) (Post, error) {
	var restored Post
	err := s.store.WithTx(ctx, func(tx postStore) error {
		post, err := tx.FindPostUnscoped(ctx, postID)
		if err != nil {
			return err
		}
		if !post.DeletedAt.Valid {
			return ErrPostNotFound
		}
		if err := tx.RestorePost(ctx, &post); err != nil {
			return err
		}
		restored, err = tx.FindPostForWrite(ctx, postID)
		return err
	})
	if err != nil {
		return Post{}, fmt.Errorf("restore post %d: %w", postID, err)
	}
	return restored, nil
}

func (s *BlogService) MonthlyPostStats(ctx context.Context, year int) ([]MonthlyStat, error) {
	rows, err := s.store.MonthlyStats(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("monthly post stats %d: %w", year, err)
	}
	return rows, nil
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

func normalizeTagNames(names []string) ([]string, error) {
	out := make([]string, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || len([]rune(name)) > 32 {
			return nil, ErrInvalidTagName
		}
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	return out, nil
}

func resolveTags(ctx context.Context, tx postStore, names []string) ([]Tag, error) {
	clean, err := normalizeTagNames(names)
	if err != nil {
		return nil, err
	}
	tags := make([]Tag, 0, len(clean))
	for _, name := range clean {
		tag, err := tx.FirstOrCreateTag(ctx, name)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

// 与 003 迁移中的库级触发器保持一致的应用层校验，提前给出领域错误。
const (
	maxTitleLength   = 200
	maxContentLength = 100000
	maxCommentLength = 10000
)

func validateTitle(title string) error {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" || len([]rune(trimmed)) > maxTitleLength {
		return ErrInvalidPostEdit
	}
	return nil
}

func validateContent(content string) error {
	if len([]rune(content)) > maxContentLength {
		return ErrInvalidPostEdit
	}
	return nil
}

func validateComment(content string) error {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" || len([]rune(content)) > maxCommentLength {
		return ErrInvalidComment
	}
	return nil
}

// PurgeExpiredDeleted 按保留期物理清除过期的软删除文章、评论与用户。
// 先删子行再删父行，保持 RESTRICT 外键与 post_tags 级联契约，跳过计数钩子。
func (s *BlogService) PurgeExpiredDeleted(ctx context.Context, retention time.Duration) (int, error) {
	if retention <= 0 {
		return 0, ErrInvalidRetention
	}
	cutoff := time.Now().Add(-retention)
	purged := 0
	err := s.store.WithTx(ctx, func(tx postStore) error {
		posts, err := tx.ExpiredDeletedPosts(ctx, cutoff)
		if err != nil {
			return err
		}
		for _, post := range posts {
			if err := tx.HardDeleteCommentsOfPost(ctx, post.ID); err != nil {
				return err
			}
			if err := tx.HardDeletePost(ctx, post.ID); err != nil {
				return err
			}
			purged++
		}
		users, err := tx.ExpiredDeletedUsers(ctx, cutoff)
		if err != nil {
			return err
		}
		for _, user := range users {
			if err := tx.HardDeleteUser(ctx, user.ID); err != nil {
				return fmt.Errorf("purge user %d (still referenced by live posts): %w", user.ID, err)
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("purge expired deleted: %w", err)
	}
	return purged, nil
}

// SoftDeleteUser 防止产生孤儿作者：存在未删除文章时拒绝软删除用户。
func (s *BlogService) SoftDeleteUser(ctx context.Context, userID uint) error {
	return s.store.WithTx(ctx, func(tx postStore) error {
		user, err := tx.FindUser(ctx, userID)
		if err != nil {
			return err
		}
		count, err := tx.CountLivePostsOfUser(ctx, userID)
		if err != nil {
			return err
		}
		if count > 0 {
			return ErrUserHasPosts
		}
		return tx.DeleteUser(ctx, &user)
	})
}
