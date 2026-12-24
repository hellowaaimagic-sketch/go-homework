package gobasic

func IsPalindrome(x int) bool {
	// 负数不是回文。末尾为 0 的正数反转后会丢掉这一位，只反转一半时必须先排除。
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}

	reverted := 0
	for x > reverted {
		reverted = reverted*10 + x%10
		x /= 10
	}

	// 奇数位时中间位落在 reverted 末尾，去掉后再和前半段比较。
	return x == reverted || x == reverted/10
}
