// 题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
//   - 考察点 ：通道的基本使用、协程间通信。
package main

import (
	"fmt"
	"io"
	"os"
)

func produce(ch chan<- int, count int) {
	defer close(ch)
	for i := 1; i <= count; i++ {
		ch <- i
	}
}

func consume(ch <-chan int, w io.Writer) {
	for v := range ch {
		fmt.Fprintln(w, v)
	}
}

func main() {
	ch := make(chan int)

	go produce(ch, 10)
	consume(ch, os.Stdout)
}
