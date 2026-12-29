// 题目 ：编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
//   - 考察点 ： go 关键字的使用、协程的并发执行。
package main

import (
	"fmt"
	"sync"
)

func oddNumbers() []int {
	var nums []int
	for i := 1; i <= 10; i += 2 {
		nums = append(nums, i)
	}
	return nums
}

func evenNumbers() []int {
	var nums []int
	for i := 2; i <= 10; i += 2 {
		nums = append(nums, i)
	}
	return nums
}

func main() {
	var wg sync.WaitGroup

	// 打印从1～10的奇数
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, n := range oddNumbers() {
			fmt.Println("odd =>", n)
		}
	}()

	// 打印从2～10的偶数
	wg.Add(1)
	go func() {
		defer wg.Done()
		for _, n := range evenNumbers() {
			fmt.Println("even =>", n)
		}
	}()

	wg.Wait()
	fmt.Println("done")
}
