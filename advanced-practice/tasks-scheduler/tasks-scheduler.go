// 综合练习：
// 实现一个简单的任务调度器
// 支持并发执行多个任务
// 使用context控制任务超时
package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Task func(context.Context) error

type Result struct {
	Index int
	Cost  time.Duration
	Err   error
}

type Scheduler struct {
	timeout time.Duration
}

func NewScheduler(timeout time.Duration) *Scheduler {
	return &Scheduler{timeout: timeout}
}

// Run 并发执行所有任务，返回与 tasks 下标一一对应的结果。
// timeout <= 0 时只受 ctx 约束；任务需监听 ctx.Done() 才能在超时后及时退出。
func (s *Scheduler) Run(ctx context.Context, tasks []Task) []Result {
	if s == nil {
		s = NewScheduler(0)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	results := make([]Result, len(tasks))
	var wg sync.WaitGroup
	for i, task := range tasks {
		wg.Add(1)
		go func(i int, task Task) {
			defer wg.Done()
			taskCtx, cancel := s.taskContext(ctx)
			defer cancel()
			start := time.Now()
			err := runTask(taskCtx, task)
			results[i] = Result{Index: i, Cost: time.Since(start), Err: err}
		}(i, task)
	}
	wg.Wait()
	return results
}

func (s *Scheduler) taskContext(ctx context.Context) (context.Context, context.CancelFunc) {
	if s.timeout > 0 {
		return context.WithTimeout(ctx, s.timeout)
	}
	return context.WithCancel(ctx)
}

func runTask(ctx context.Context, task Task) error {
	if task == nil {
		return nil
	}
	done := make(chan error, 1)
	go func() {
		done <- task(ctx)
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		select {
		case err := <-done:
			return err
		default:
		}
		// 等待任务响应取消，避免 Run 返回后还有任务协程在运行。
		<-done
		return ctx.Err()
	}
}

func main() {
	scheduler := NewScheduler(200 * time.Millisecond)
	tasks := []Task{
		func(ctx context.Context) error {
			time.Sleep(80 * time.Millisecond)
			fmt.Println("task0 完成")
			return nil
		},
		func(ctx context.Context) error {
			select {
			case <-time.After(500 * time.Millisecond):
				fmt.Println("task1 完成")
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
		func(ctx context.Context) error {
			return errors.New("task2 执行失败")
		},
		nil,
	}

	for _, result := range scheduler.Run(context.Background(), tasks) {
		if result.Err != nil {
			fmt.Printf("task%d 失败, 耗时 %v, 错误: %v\n", result.Index, result.Cost, result.Err)
			continue
		}
		fmt.Printf("task%d 完成, 耗时 %v\n", result.Index, result.Cost)
	}

	parentCtx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	slow := func(ctx context.Context) error {
		select {
		case <-time.After(time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	for _, result := range NewScheduler(0).Run(parentCtx, []Task{slow}) {
		fmt.Printf("父 context 超时: task%d 错误: %v\n", result.Index, result.Err)
	}
}
