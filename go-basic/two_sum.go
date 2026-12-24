package gobasic

func TwoSum(nums []int, target int) []int {
	seen := make(map[int]int)
	for i, n := range nums {
		// 先查补数再写入，避免同一个下标被用两次。
		if j, ok := seen[target-n]; ok {
			return []int{j, i}
		}
		seen[n] = i
	}
	return []int{}
}
