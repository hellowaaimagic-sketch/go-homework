# Go 作业

按阶段完成作业。每个阶段是一个独立目录和 Go module，目录内自带 README。

## 目录

| 阶段 | 目录 | 说明 |
|---|---|---|
| Go 基础 | [`go-basic/`](go-basic/) | 8 道基础算法题 |
| Basics 课后练习 | [`basics-practice/`](basics-practice/) | 计算器、学生管理、银行账户 |
| Go 进阶 | `go-advanced/` |  |
| GORM | `gorm/` |  |
| Gin | `gin/` | |
| 个人博客系统后端 | `blog/` |  |

## 环境

- Go 1.20

## 运行测试

进入对应阶段目录后执行：

```bash
cd go-basic
go test -v ./...
```

推送到 GitHub 后，`.github/workflows/grading.yml` 会扫描各个 `go.mod` 并运行测试。任一模块失败，流水线记为失败。

## Go 基础

1. Single Number（只出现一次的数字）
2. Is Palindrome（回文数）
3. Is Valid Parentheses（有效的括号）
4. Longest Common Prefix（最长公共前缀）
5. Plus One（加一）
6. Remove Duplicates（删除有序数组中的重复项）
7. Merge Intervals（合并区间）
8. Two Sum（两数之和）

题目、文件对照和本阶段测试说明见 [`go-basic/README.md`](go-basic/README.md)。

## Basics 课后练习

1. Calculator（计算器）
2. Student Store（学生管理系统）
3. Account（银行账户）

题目、文件对照和本阶段测试说明见 [`basics-practice/README.md`](basics-practice/README.md)。

## Go 进阶

## GORM

## Gin

## 个人博客系统后端
