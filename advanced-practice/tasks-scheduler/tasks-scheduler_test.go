package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSchedulerRunsTasksConcurrently(t *testing.T) {
	const n = 3
	ready := make(chan struct{}, n)
	start := make(chan struct{})
	tasks := make([]Task, n)
	for i := range tasks {
		tasks[i] = func(ctx context.Context) error {
			ready <- struct{}{}
			<-start
			return nil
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

	results := NewScheduler(0).Run(context.Background(), tasks)
	<-done
	if len(results) != n {
		t.Fatalf("Run returned %d results, want %d", len(results), n)
	}
	for i, result := range results {
		if result.Index != i || result.Err != nil {
			t.Errorf("results[%d] = %+v, want Index=%d and nil error", i, result, i)
		}
	}
}

func TestSchedulerPerTaskTimeout(t *testing.T) {
	const timeout = 60 * time.Millisecond
	slow := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}
	fast := func(ctx context.Context) error {
		time.Sleep(10 * time.Millisecond)
		return nil
	}

	results := NewScheduler(timeout).Run(context.Background(), []Task{slow, fast})
	if len(results) != 2 {
		t.Fatalf("Run returned %d results, want 2", len(results))
	}
	if !errors.Is(results[0].Err, context.DeadlineExceeded) {
		t.Errorf("slow task error = %v, want context.DeadlineExceeded", results[0].Err)
	}
	if results[0].Cost < timeout {
		t.Errorf("slow task cost = %v, want >= %v", results[0].Cost, timeout)
	}
	if results[1].Err != nil {
		t.Errorf("fast task error = %v, want nil", results[1].Err)
	}
	if results[1].Cost >= timeout {
		t.Errorf("fast task cost = %v, want < %v", results[1].Cost, timeout)
	}
}

func TestSchedulerParentContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	task := func(ctx context.Context) error {
		close(release)
		<-ctx.Done()
		return ctx.Err()
	}

	resultsCh := make(chan []Result, 1)
	go func() {
		resultsCh <- NewScheduler(time.Second).Run(ctx, []Task{task})
	}()

	select {
	case <-release:
	case <-time.After(2 * time.Second):
		cancel()
		t.Fatal("task did not start")
	}
	cancel()

	select {
	case results := <-resultsCh:
		if len(results) != 1 || !errors.Is(results[0].Err, context.Canceled) {
			t.Errorf("Run results = %+v, want one context.Canceled error", results)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after parent context cancellation")
	}
}

func TestSchedulerTaskErrorNilAndEmpty(t *testing.T) {
	wantErr := errors.New("boom")
	results := NewScheduler(time.Second).Run(context.Background(), []Task{
		func(context.Context) error { return wantErr },
		nil,
	})
	if len(results) != 2 {
		t.Fatalf("Run returned %d results, want 2", len(results))
	}
	if results[0].Err != wantErr {
		t.Errorf("results[0].Err = %v, want %v", results[0].Err, wantErr)
	}
	if results[1].Err != nil {
		t.Errorf("nil task error = %v, want nil", results[1].Err)
	}
	for _, tasks := range [][]Task{nil, {}} {
		if got := NewScheduler(0).Run(context.Background(), tasks); len(got) != 0 {
			t.Errorf("Run with %v tasks = %+v, want empty", tasks, got)
		}
	}
}

func TestSchedulerWithoutPerTaskTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
	defer cancel()
	task := func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}

	results := NewScheduler(0).Run(ctx, []Task{task})
	if len(results) != 1 || !errors.Is(results[0].Err, context.DeadlineExceeded) {
		t.Errorf("Run results = %+v, want one context.DeadlineExceeded error", results)
	}
}

func TestSchedulerNilDefaults(t *testing.T) {
	for _, s := range []*Scheduler{nil, NewScheduler(-time.Second)} {
		results := s.Run(nil, []Task{nil})
		if len(results) != 1 || results[0].Err != nil {
			t.Errorf("Run with scheduler %v = %+v, want one nil-error result", s, results)
		}
	}
}

func TestSchedulerWaitsForCanceledTasks(t *testing.T) {
	exited := make(chan struct{})
	task := func(ctx context.Context) error {
		defer close(exited)
		<-ctx.Done()
		time.Sleep(20 * time.Millisecond)
		return ctx.Err()
	}

	results := NewScheduler(40*time.Millisecond).Run(context.Background(), []Task{task})
	select {
	case <-exited:
	default:
		t.Fatal("Run returned before canceled task exited")
	}
	if len(results) != 1 || !errors.Is(results[0].Err, context.DeadlineExceeded) {
		t.Errorf("Run results = %+v, want one context.DeadlineExceeded error", results)
	}
}
