package main

import (
	"sync"
	"testing"
	"time"
)

func TestRunTasksExecutesAllAndReportsCosts(t *testing.T) {
	durations := []time.Duration{10 * time.Millisecond, 20 * time.Millisecond, 30 * time.Millisecond}
	tasks := make([]func(), len(durations))
	for i, d := range durations {
		duration := d
		tasks[i] = func() { time.Sleep(duration) }
	}

	var mu sync.Mutex
	costs := make([]time.Duration, len(tasks))
	runTasks(tasks, func(index int, cost time.Duration) {
		mu.Lock()
		costs[index] = cost
		mu.Unlock()
	})

	for i, d := range durations {
		if costs[i] < d {
			t.Errorf("task%d cost = %v, want >= %v", i, costs[i], d)
		}
	}
}

func TestRunTasksConcurrently(t *testing.T) {
	const n = 3
	ready := make(chan struct{}, n)
	start := make(chan struct{})
	tasks := make([]func(), n)
	for i := range tasks {
		tasks[i] = func() {
			ready <- struct{}{}
			<-start
		}
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer close(start)
		for i := 0; i < n; i++ {
			select {
			case <-ready:
			case <-time.After(2 * time.Second):
				t.Error("tasks did not run concurrently")
				return
			}
		}
	}()

	finished := make(chan struct{})
	go func() {
		runTasks(tasks, nil)
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(3 * time.Second):
		t.Fatal("runTasks timed out")
	}
	<-done
}

func TestTaskSchedulerEmptyAndNilTask(t *testing.T) {
	TaskScheduler(nil)
	TaskScheduler([]func(){nil})
}
