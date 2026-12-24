package gobasic

func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]
	for _, str := range strs[1:] {
		for i := 0; i < len(prefix); i++ {
			// 当前字符串比前缀短时，公共前缀只能取到它的末尾。
			if i >= len(str) || str[i] != prefix[i] {
				prefix = prefix[:i]
				break
			}
		}
	}
	return prefix
}
