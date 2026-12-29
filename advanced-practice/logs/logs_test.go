package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

type blockedWriter struct {
	entered chan struct{}
	release chan struct{}
	buf     bytes.Buffer
}

func (w *blockedWriter) Write(p []byte) (int, error) {
	select {
	case w.entered <- struct{}{}:
	default:
	}
	<-w.release
	return w.buf.Write(p)
}

func TestLoggerWritesAllLogsConcurrently(t *testing.T) {
	const goroutines, perGoroutine = 8, 25
	var buf bytes.Buffer
	logger := NewLogger(&buf)

	var submit sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		submit.Add(1)
		go func(g int) {
			defer submit.Done()
			for i := 0; i < perGoroutine; i++ {
				logger.Log("INFO", fmt.Sprintf("g%d-msg%02d", g, i))
			}
		}(g)
	}
	submit.Wait()
	logger.Wait()

	output := buf.String()
	lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
	if len(lines) != goroutines*perGoroutine {
		t.Fatalf("line count = %d, want %d", len(lines), goroutines*perGoroutine)
	}
	for _, line := range lines {
		if !strings.Contains(line, "[INFO] ") {
			t.Errorf("line %q missing level INFO", line)
		}
	}
	for g := 0; g < goroutines; g++ {
		for i := 0; i < perGoroutine; i++ {
			msg := fmt.Sprintf("g%d-msg%02d", g, i)
			if count := strings.Count(output, msg); count != 1 {
				t.Errorf("message %q appears %d times, want 1", msg, count)
			}
		}
	}
}

func TestLoggerIsAsync(t *testing.T) {
	writer := &blockedWriter{
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
	logger := NewLogger(writer)

	logger.Log("WARN", "async message")
	select {
	case <-writer.entered:
	case <-time.After(2 * time.Second):
		t.Fatal("Log did not start writing asynchronously")
	}

	waited := make(chan struct{})
	go func() {
		logger.Wait()
		close(waited)
	}()
	select {
	case <-waited:
		t.Fatal("Wait returned before writer finished")
	case <-time.After(20 * time.Millisecond):
	}

	close(writer.release)
	select {
	case <-waited:
	case <-time.After(2 * time.Second):
		t.Fatal("Wait did not return after writer finished")
	}
	if got := writer.buf.String(); !strings.Contains(got, "[WARN] async message\n") {
		t.Errorf("output = %q, want level WARN and message %q", got, "async message")
	}
}

func TestLoggerWaitWithNoLogs(t *testing.T) {
	NewLogger(&bytes.Buffer{}).Wait()
}

func TestLoggerNilWriterDefaultsToStdout(t *testing.T) {
	logger := NewLogger(nil)
	if logger.writer != os.Stdout {
		t.Errorf("NewLogger(nil).writer = %v, want os.Stdout", logger.writer)
	}
	logger.Log("INFO", "stdout message")
	logger.Wait()
}
