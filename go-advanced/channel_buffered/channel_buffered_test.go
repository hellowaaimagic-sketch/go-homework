package main

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestProducerSendsAllValues(t *testing.T) {
	ch := producer(10, 100)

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

func TestConsumerPrintsAllValues(t *testing.T) {
	ch := producer(10, 100)

	var buf bytes.Buffer
	consumer(ch, "A", &buf)

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != 100 {
		t.Fatalf("printed %d lines, want 100", len(lines))
	}
	for i, line := range lines {
		want := fmt.Sprintf("A => %d", i+1)
		if line != want {
			t.Fatalf("line[%d] = %q, want %q", i, line, want)
		}
	}
}

type syncWriter struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (w *syncWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

func TestMultipleConsumersShareChannel(t *testing.T) {
	ch := producer(10, 100)
	out := &syncWriter{}

	var wg sync.WaitGroup
	wg.Add(2)
	for _, name := range []string{"A", "B"} {
		go func(name string) {
			defer wg.Done()
			consumer(ch, name, out)
		}(name)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSuffix(out.buf.String(), "\n"), "\n")
	if len(lines) != 100 {
		t.Fatalf("printed %d lines, want 100", len(lines))
	}
	seen := make(map[int]bool, 100)
	for _, line := range lines {
		var name string
		var v int
		if _, err := fmt.Sscanf(line, "%s => %d", &name, &v); err != nil {
			t.Fatalf("unexpected line %q: %v", line, err)
		}
		if name != "A" && name != "B" {
			t.Fatalf("unexpected consumer %q", name)
		}
		if v < 1 || v > 100 || seen[v] {
			t.Fatalf("duplicate or out-of-range value %d in %q", v, line)
		}
		seen[v] = true
	}
}
