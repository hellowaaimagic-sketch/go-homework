// 题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
//   - 考察点 ：协程原理、并发任务调度。
package main

import (
	"fmt"
	"sync"
	"time"
)

func runTasks(tasks []func(), report func(index int, cost time.Duration)) {
	var wg sync.WaitGroup
	for index, task := range tasks {
		wg.Add(1)
		go func(index int, task func()) {
			defer wg.Done()
			if task == nil {
				task = func() {}
			}
			start := time.Now()
			task()
			if report != nil {
				report(index, time.Since(start))
			}
		}(index, task)
	}
	wg.Wait()
}

func TaskScheduler(tasks []func()) {
	runTasks(tasks, func(index int, cost time.Duration) {
		fmt.Printf("task%d cost => %v\n", index, cost)
	})
}

func main() {
	tasks := make([]func(), 0, 5)
	for i, d := range []time.Duration{
		100 * time.Millisecond,
		300 * time.Millisecond,
		200 * time.Millisecond,
		500 * time.Millisecond,
		150 * time.Millisecond,
	} {
		index, duration := i, d
		tasks = append(tasks, func() {
			fmt.Printf("task%d start, sleep %v\n", index, duration)
			time.Sleep(duration)
			fmt.Printf("task%d done\n", index)
		})
	}

	fmt.Println("all tasks start")
	TaskScheduler(tasks)
	fmt.Println("all tasks done")
}
