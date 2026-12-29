// 并发练习：
// 实现一个并发安全的日志系统
// 使用goroutine异步写入日志
// 使用WaitGroup确保所有日志都被写入
package main

import (
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Logger struct {
	mu     sync.Mutex
	writer io.Writer
	wg     sync.WaitGroup
}

func NewLogger(w io.Writer) *Logger {
	if w == nil {
		w = os.Stdout
	}
	return &Logger{writer: w}
}

func (l *Logger) Log(level, message string) {
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		line := fmt.Sprintf("[%s] [%s] %s\n", time.Now().Format(time.RFC3339), level, message)
		l.mu.Lock()
		defer l.mu.Unlock()
		fmt.Fprint(l.writer, line)
	}()
}

// Wait 等待已提交的日志写入完成；等待期间不应再调用 Log。
func (l *Logger) Wait() {
	l.wg.Wait()
}

func main() {
	logger := NewLogger(nil)
	for i := 0; i < 10; i++ {
		logger.Log("INFO", fmt.Sprintf("message %d", i))
	}
	logger.Wait()
}
