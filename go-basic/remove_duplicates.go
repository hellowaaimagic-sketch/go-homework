package gobasic

// RemoveDuplicates 处理有序数组 nums。
// 名字里的 Remove 指把不重复的值依次放到前 k 位，并返回新长度 k；
// 切片本身不会变短，k 之后的元素可以忽略。调用方若要真正截短，使用 nums[:k]。
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	k := 1
	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[i-1] {
			nums[k] = nums[i]
			k++
		}
	}
	return k
}
