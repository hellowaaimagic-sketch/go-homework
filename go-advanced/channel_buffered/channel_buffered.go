// 题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
//   - 考察点 ：通道的缓冲机制。
package main

import (
	"fmt"
	"io"
	"os"
	"sync"
)

func producer(bufferSize, count int) <-chan int {
	ch := make(chan int, bufferSize)

	go func() {
		defer close(ch)
		for i := 1; i <= count; i++ {
			ch <- i
		}
	}()

	return ch
}

func consumer(ch <-chan int, name string, w io.Writer) {
	for v := range ch {
		fmt.Fprintln(w, name, "=>", v)
	}
}

func main() {
	ch := producer(10, 100)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		consumer(ch, "A", os.Stdout)
	}()
	wg.Wait()
}
