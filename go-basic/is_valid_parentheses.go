package gobasic

/**
* 功能：判断一个字符串是否是有效的括号
* 参数：待判断的字符串
 */
func IsValidParentheses(s string) bool {
	if len(s)%2 != 0 {
		return false
	}

	stack := []rune{}
	for _, char := range s {
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else {
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack)-1]
			if (char == ')' && top == '(') || (char == ']' && top == '[') || (char == '}' && top == '{') {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		}
	}
	return len(stack) == 0
}
