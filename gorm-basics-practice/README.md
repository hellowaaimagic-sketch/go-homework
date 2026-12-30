# GORM 博客

本目录是 GORM 阶段作业，独立 Go module：`gorm-basics-practice`。题目都围绕同一套博客模型，所以实现放在同一个包里，不按题目拆子目录；工程化改造按文件与类型分层：`model.go`（模型与钩子）、`migrate.go` + `migrations/`（版本化迁移与连接）、`repository.go`（存储访问与查询 Scope）、`service.go`（业务事务与分页）、`query.go`（题目要求的兼容入口），`features_test.go` 覆盖博客扩展功能。

## 运行测试

```bash
cd gorm-basics-practice
go test -v ./...
go test -race -v ./...
```

推送到 GitHub 后，`.github/workflows/grading.yml` 会扫描各目录下的 `go.mod` 并运行测试。测试使用内存 SQLite，不需要单独准备数据库。

## 题目与代码

| 题目 | 代码 |
|---|---|
| 1. 模型定义 | [model.go](model.go) 的 `User`、`Post`、`Comment`；[migrate.go](migrate.go) 的 `Migrate` |
| 2. 关键查询 | [query.go](query.go) 的 `PostsByUser`、`PostWithMostComments`；[service.go](service.go) 的分页查询 |
| 3. 钩子函数 | [model.go](model.go) 的 `(*Post).AfterCreate`、`(*Post).BeforeDelete`、`(*Post).AfterDelete`、`(*Comment).AfterCreate`、`(*Comment).BeforeDelete`、`(*Comment).AfterDelete` |

### 题目1：模型定义

`User` 与 `Post` 是一对多，`Post` 与 `Comment` 是一对多。

- `User`：`ID`、`Name`、`PostCount`、`CreatedAt`、`UpdatedAt`、`DeletedAt`，以及 `Posts`
- `Post`：`ID`、`Title`、`Content`、`UserID`、`CommentStatus`（默认「无评论」）、`CommentCount`、`CreatedAt`、`UpdatedAt`、`DeletedAt`，以及 `Comments`
- `Comment`：`ID`、`Content`、`PostID`、`CreatedAt`、`UpdatedAt`、`DeletedAt`
- 外键、非空约束、索引与 `ON DELETE RESTRICT` 由 [migrations/001_init.sql](migrations/001_init.sql) 定义，并与模型标签保持一致；禁止数据库级联删除是为了不让钩子被绕过。

`Migrate` 执行版本化 SQL 迁移并记录在 `schema_migrations`，幂等且可重复调用；`Rollback` 回滚最近一个版本。生产连接请用 `OpenDB(dsn)`，它会强制打开 SQLite 的 `foreign_keys(1)` 与 `busy_timeout(5000)`，并限制单连接。

### 题目2：关键查询

- `PostsByUser` 保留原签名，委托 `BlogService` 查询某用户文章并附带评论，内部设置了结果上限（1000 篇）避免无界内存占用。
- `PostWithMostComments` 保留原签名，按冗余 `comment_count` 与 `id` 排序取评论数最多的文章；数量相同时返回 ID 较小的一篇，没有文章时返回 `gorm.ErrRecordNotFound`。
- 业务代码推荐 `NewBlogService(db).ListUserPosts(ctx, userID, Page{Limit: 20, Offset: 0})` 与 `MostCommentedPost(ctx)`：支持 `context` 超时取消、分页与每篇评论数上限，空表返回 `ErrNoPosts`。

### 题目3：钩子函数

- `(*Post).AfterCreate`：文章创建后，用表达式原子递增作者的 `PostCount`，作者不存在时返回 `ErrUserNotFound` 回滚创建。
- `(*Post).BeforeDelete` / `AfterDelete`：按实际删除条件解析受影响用户，原子递减 `PostCount`。
- `(*Comment).AfterCreate`：原子递增文章的 `CommentCount`。历史契约要求直接 `db.Create(&Comment{})` 时不改 `CommentStatus`，因此业务写入口 `BlogService.CreateComment` 会在同一事务内同步状态；业务读取结果也按 `CommentCount` 推导状态。
- `(*Comment).BeforeDelete` / `AfterDelete`：按实际删除条件解析待删评论所属文章及条数（覆盖只带主键、`Delete(&Comment{}, id)` 与批量条件删除），在一条 UPDATE 中原子递减 `CommentCount` 并推导 `CommentStatus`，数量为 0 时标成「无评论」。

### 博客扩展功能

在不改变题目契约的前提下，按个人博客的真实需求补齐了以下能力，对应教案中的知识点：

| 博客功能 | 实现 | 对应知识点 |
|---|---|---|
| 文章局部编辑、发布/撤回 | `service.go` 的 `EditPost`、`PublishPost`；`repository.go` 的 `UpdatePostFields` | `Updates`、`Select`、Scopes、显式乐观锁 |
| 编辑页全量替换（允许清空正文） | `ReplacePostContent`、`SavePost` | `Save` 更新含零值、`Omit` 保护关联 |
| 前台文章列表 | `ListPublicPosts`、`SearchPosts`、`scopeKeyword` / `scopeWrittenBetween` / `scopeTag` / `scopePage` | `LIKE`、`BETWEEN`、`Scopes`、自定义预加载、分页 |
| 文章标签 | `Tag` 与 `Post` 多对多、`migrations/002_tags.sql`、`CreatePostWithTags`、`SetPostTags` 等 | Many to Many、`uniqueIndex`、`FullSaveAssociations`、Association API（Replace/Append/Delete/Clear/Count/Find） |
| 后台并发编辑保护 | `Post.Version` + `WHERE version = ?` + `version + 1`，冲突返回 `ErrVersionConflict` | 乐观锁、`RowsAffected` 冲突检测 |
| 回收站 | `ListDeletedPosts`、`RestorePost` | `Unscoped()` 查询与恢复、与删除钩子对称补回计数 |
| 月度发文统计 | `MonthlyStats` | `Joins` + `Group` + `Scan` 聚合、`COUNT(DISTINCT)` |

刻意没有硬塞的内容：版本化 SQL 迁移已取代 `AutoMigrate`（便于约束与复合索引演进）；GORM 没有内置 `gorm:"version"` 标签的乐观锁，故显式比对版本号；并发计数已用原子表达式解决，无需 `FOR UPDATE`；单人博客没有多操作人审计字段，也不必用手动事务或保存点。

### 领域错误

`ErrUserNotFound`、`ErrPostNotFound`、`ErrCommentNotFound`、`ErrNoPosts`、`ErrInvalidPage`、`ErrInvalidPostEdit`、`ErrVersionConflict`、`ErrInvalidTagName` 由 `model.go` 定义，业务层用 `%w` 包装底层错误，调用方用 `errors.Is` 判断。
