// 题目 ：实现一个函数，接收一个整数切片的指针，将切片中的每个元素乘以2。
//   - 考察点 ：指针运算、切片操作。
package main

import "fmt"

func DoubleSlice(sliceData *[]int) {
	if sliceData == nil {
		return
	}
	for index, v := range *sliceData {
		(*sliceData)[index] = v * 2
	}
}

func main() {
	sliceData := []int{1, 2, 3, 4, 5}
	fmt.Println("before=>", sliceData)
	DoubleSlice(&sliceData)
	fmt.Println("after=>", sliceData)
}
