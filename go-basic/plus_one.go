package gobasic

func PlusOne(digits []int) []int {
	if len(digits) == 0 {
		return []int{1}
	}

	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0
	}

	// 每一位都是 9 时，进位会多出一位。
	result := make([]int, len(digits)+1)
	result[0] = 1
	return result
}
