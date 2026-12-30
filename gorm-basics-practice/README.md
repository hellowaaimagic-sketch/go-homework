# GORM 博客

本目录是 GORM 阶段作业，独立 Go module：`gorm-basics-practice`。题目都围绕同一套博客模型，所以实现放在同一个包里，不按题目拆子目录。

## 运行测试

```bash
cd gorm-basics-practice
go test -v ./...
```

推送到 GitHub 后，`.github/workflows/grading.yml` 会扫描各目录下的 `go.mod` 并运行测试。测试使用内存 SQLite，不需要单独准备数据库。

## 题目与代码

| 题目 | 代码 |
|---|---|
| 1. 模型定义 | [model.go](model.go) 的 `User`、`Post`、`Comment`；[migrate.go](migrate.go) 的 `Migrate` |
| 2. 关键查询 | [query.go](query.go) 的 `PostsByUser`、`PostWithMostComments` |
| 3. 钩子函数 | [model.go](model.go) 的 `(*Post).AfterCreate`、`(*Comment).BeforeDelete`、`(*Comment).AfterDelete` |

### 题目1：模型定义

`User` 与 `Post` 是一对多，`Post` 与 `Comment` 是一对多。

- `User`：`ID`、`Name`、`PostCount`，以及 `Posts`
- `Post`：`ID`、`Title`、`Content`、`UserID`、`CommentStatus`（默认「无评论」），以及 `Comments`
- `Comment`：`ID`、`Content`、`PostID`

`Migrate` 用 `AutoMigrate` 创建这三张表。

### 题目2：关键查询

- `PostsByUser` 查询某个用户发布的全部文章，并预加载每篇文章的评论。
- `PostWithMostComments` 查询评论数量最多的文章。数量相同时返回 ID 较小的一篇。没有文章时返回 `gorm.ErrRecordNotFound`。

### 题目3：钩子函数

- `(*Post).AfterCreate`：文章创建后，把对应用户的 `PostCount` 加 1。
- `(*Comment).BeforeDelete`：按主键删除时，传入的评论可能没有 `PostID`，删除前先查出所属文章。
- `(*Comment).AfterDelete`：统计该文章剩余评论。数量为 0 时，把文章的 `CommentStatus` 更新为「无评论」。
