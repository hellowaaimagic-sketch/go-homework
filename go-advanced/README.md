# Go 进阶

本目录是 Go 进阶阶段作业，独立 Go module：`advanced-practice`。

## 运行测试

```bash
cd go-advanced
go test -v ./...
```

推送到 GitHub 后，`.github/workflows/grading.yml` 会扫描各目录下的 `go.mod` 并运行测试。

## 题目与目录

每题一个子目录，目录内放实现文件和对应的 `_test.go` 测试文件。

| 题目 | 目录 |
|---|---|
| 1. 指针：整数指针加 10 | [pointer_add10/](pointer_add10/) |
| 2. 指针：切片元素乘 2 | [pointer_double_slice/](pointer_double_slice/) |
| 3. Goroutine：奇偶协程打印 | [goroutine_odd_even/](goroutine_odd_even/) |
| 4. Goroutine：任务调度器 | [goroutine_task_scheduler/](goroutine_task_scheduler/) |
| 5. 面向对象：Shape 接口 | [oop_shape/](oop_shape/) |
| 6. 面向对象：Person/Employee 组合 | [oop_composition/](oop_composition/) |
| 7. Channel：两协程通信 | [channel_comm/](channel_comm/) |
| 8. Channel：带缓冲通道 | [channel_buffered/](channel_buffered/) |
| 9. 锁机制：sync.Mutex 计数器 | [mutex_counter/](mutex_counter/) |
| 10. 锁机制：atomic 计数器 | [atomic_counter/](atomic_counter/) |

## 题目详情

### ✅ 指针
1. 编写一个 Go 程序，定义一个函数，该函数接收一个整数指针作为参数，在函数内部将该指针指向的值增加 10，然后在主函数中调用该函数并输出修改后的值。
   - 考察点：指针的使用、值传递与引用传递的区别。
2. 实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以 2。
   - 考察点：指针运算、切片操作。

### ✅ Goroutine
1. 编写一个程序，使用 `go` 关键字启动两个协程，一个协程打印从 1 到 10 的奇数，另一个协程打印从 2 到 10 的偶数。
   - 考察点：`go` 关键字的使用、协程的并发执行。
2. 设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
   - 考察点：协程原理、并发任务调度。

### ✅ 面向对象
1. 定义一个 `Shape` 接口，包含 `Area()` 和 `Perimeter()` 两个方法。然后创建 `Rectangle` 和 `Circle` 结构体，实现 `Shape` 接口。在主函数中，创建这两个结构体的实例，并调用它们的 `Area()` 和 `Perimeter()` 方法。
   - 考察点：接口的定义与实现、面向对象编程风格。
2. 使用组合的方式创建一个 `Person` 结构体，包含 `Name` 和 `Age` 字段，再创建一个 `Employee` 结构体，组合 `Person` 结构体并添加 `EmployeeID` 字段。为 `Employee` 结构体实现一个 `PrintInfo()` 方法，输出员工的信息。
   - 考察点：组合的使用、方法接收者。

### ✅ Channel
1. 编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从 1 到 10 的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
   - 考察点：通道的基本使用、协程间通信。
2. 实现一个带有缓冲的通道，生产者协程向通道中发送 100 个整数，消费者协程从通道中接收这些整数并打印。
   - 考察点：通道的缓冲机制。

### ✅ 锁机制
1. 编写一个程序，使用 `sync.Mutex` 来保护一个共享的计数器。启动 10 个协程，每个协程对计数器进行 1000 次递增操作，最后输出计数器的值。
   - 考察点：`sync.Mutex` 的使用、并发数据安全。
2. 使用原子操作（`sync/atomic` 包）实现一个无锁的计数器。启动 10 个协程，每个协程对计数器进行 1000 次递增操作，最后输出计数器的值。
   - 考察点：原子操作、并发数据安全。
