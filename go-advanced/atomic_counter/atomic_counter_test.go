package main

import (
	"sync"
	"testing"
)

func TestAtomicCounterConcurrent(t *testing.T) {
	const goroutines, increments = 10, 1000

	var counter AtomicCounter
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < increments; j++ {
				counter.Increment()
			}
		}()
	}
	wg.Wait()

	if got := counter.Value(); got != goroutines*increments {
		t.Fatalf("counter.Value() = %d, want %d", got, goroutines*increments)
	}
}

func TestAtomicCounterValueDuringIncrements(t *testing.T) {
	const increments = 500

	var counter AtomicCounter
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < increments; i++ {
			counter.Increment()
		}
	}()
	go func() {
		defer wg.Done()
		last := int64(0)
		for i := 0; i < increments; i++ {
			v := counter.Value()
			if v < last {
				t.Errorf("counter.Value() went backwards: %d -> %d", last, v)
			}
			last = v
		}
	}()
	wg.Wait()

	if got := counter.Value(); got != increments {
		t.Fatalf("counter.Value() = %d, want %d", got, increments)
	}
}
