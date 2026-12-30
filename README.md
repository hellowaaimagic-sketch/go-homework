# Go 作业

按阶段完成作业。每个阶段是一个独立目录和 Go module，目录内自带 README。

## 目录

| 阶段 | 目录 | 说明 |
|---|---|---|
| Go 基础 | [`go-basic/`](go-basic/) | 8 道基础算法题 |
| Basics 课后练习 | [`basics-practice/`](basics-practice/) | 计算器、学生管理、银行账户 |
| Go 进阶 | `go-advanced/` |  |
| GORM | [`gorm-basics-practice/`](gorm-basics-practice/) | 博客模型、查询、钩子 |
| Gin | `gin/` | |
| 个人博客系统后端 | `blog/` |  |

## 环境

- Go 1.20

## 漏洞扫描

根目录不包含 Go 代码，也不是 Go module；`govulncheck ./...` 在根目录会因匹配不到包而报错。请按子 module 逐个扫描：

```bash
find . -name go.mod -not -path './.git/*' -print0 |
  while IFS= read -r -d '' mod; do
    (cd "$(dirname "$mod")" && govulncheck ./...) || exit 1
  done
```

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

✅ 指针

1. 题目 ：编写一个Go程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加10，然后在主函数中调用该函数并输出修改后的值。
   - 考察点 ：指针的使用、值传递与引用传递的区别。
2. 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
   - 考察点 ：指针运算、切片操作。

✅ Goroutine

1. 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
   - 考察点 ： go 关键字的使用、协程的并发执行。
2. 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
   - 考察点 ：协程原理、并发任务调度。

✅ 面向对象

1. 题目 ：定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。
   - 考察点 ：接口的定义与实现、面向对象编程风格。
2. 题目 ：使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息。
   - 考察点 ：组合的使用、方法接收者。

✅ Channel

1. 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
   - 考察点 ：通道的基本使用、协程间通信。
2. 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
   - 考察点 ：通道的缓冲机制。

✅ 锁机制

1. 题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
   - 考察点 ： sync.Mutex 的使用、并发数据安全。
2. 题目 ：使用原子操作（ sync/atomic 包）实现一个无锁的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
   - 考察点 ：原子操作、并发数据安全。

## GORM

题目、文件对照和本阶段测试说明见 [`gorm-basics-practice/README.md`](gorm-basics-practice/README.md)。

**题目1:模型定义**

- 假设你要开发一个博客系统，有以下几个实体：User（用户）、Post（文章）、Comment（评论）。
  - 要求：
    - 使用Gorm定义User、Post和Comment模型，其中User与Post是一对多关系（一个用户可以发布多篇文章），Post与Comment也是一对多关系（一篇文章可以有多个评论）。
    - 编写Go代码，使用Gorm创建这些模型对应的数据库表。

**题目2:关键查询**

- 基于上述博客系统的模型定义
  - 要求：
    - 编写Go代码，使用Gorm查询某个用户发布的所有文章及其对应的评论信息。
    - 编写Go代码，使用Gorm查询评论数量最多的文章信息。

题目3:钩子函数

- 继续使用博客系统的模型。
  - 要求：
    - 为Post模型添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
    - 为Comment模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为0，则更新文章的评论状态为“无评论“。

## Gin

## 个人博客系统后端
