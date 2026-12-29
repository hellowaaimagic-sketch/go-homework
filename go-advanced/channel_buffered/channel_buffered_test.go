package main

import (
	"sync"
	"testing"
)

func TestProducerSendsAllValues(t *testing.T) {
	ch := producer(10, 100)
	if cap(ch) != 10 {
		t.Fatalf("cap(ch) = %d, want 10", cap(ch))
	}

	var got []int
	for v := range ch {
		got = append(got, v)
	}

	if len(got) != 100 {
		t.Fatalf("received %d values, want 100", len(got))
	}
	for i, v := range got {
		if v != i+1 {
			t.Fatalf("value[%d] = %d, want %d", i, v, i+1)
		}
	}
}

func TestMultipleConsumersShareChannel(t *testing.T) {
	ch := producer(10, 100)

	var mu sync.Mutex
	var got []int
	var wg sync.WaitGroup
	wg.Add(2)
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			for v := range ch {
				mu.Lock()
				got = append(got, v)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(got) != 100 {
		t.Fatalf("received %d values, want 100", len(got))
	}
	seen := make(map[int]bool, 100)
	for _, v := range got {
		if v < 1 || v > 100 || seen[v] {
			t.Fatalf("duplicate or out-of-range value %d", v)
		}
		seen[v] = true
	}
}
