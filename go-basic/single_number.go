package gobasic

/*
*
功能：找到只出现一次的数字
参数：nums：整数数组
返回值：只出现一次的数字，是否找到（true/false）
示例：
输入: [2,2,1]
输出: 1, true
输入: [4,1,2,1,2]
输出: 4, true
输入: [1]
输出: 1, true
输入: [1,2,3,4,5,6,7,8,9,10]
输出: 任意一个只出现一次的数字, true
*/
func SingleNumber(nums []int) (int, bool) {
	var appearMap = make(map[int]int)
	for i := 0; i < len(nums); i++ {
		appearMap[nums[i]]++
	}
	for key, value := range appearMap {
		if value == 1 {
			return key, true
		}
	}
	return 0, false
}
