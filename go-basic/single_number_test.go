package gobasic

import "testing"

func countOccurrences(nums []int, target int) int {
	count := 0
	for _, n := range nums {
		if n == target {
			count++
		}
	}
	return count
}

func hasNumberAppearingOnce(nums []int) bool {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}
	for _, c := range counts {
		if c == 1 {
			return true
		}
	}
	return false
}

func TestSingleNumber(t *testing.T) {
	defer recordResult(t, "SingleNumber")
	tests := []struct {
		name      string
		nums      []int
		want      int
		wantFound bool
		// anyOnce 为 true 时，返回任意一个只出现一次的数字都算对。
		anyOnce bool
	}{
		{
			name:      "example 1",
			nums:      []int{2, 2, 1},
			want:      1,
			wantFound: true,
		},
		{
			name:      "example 2",
			nums:      []int{4, 1, 2, 1, 2},
			want:      4,
			wantFound: true,
		},
		{
			name:      "example 3 single element",
			nums:      []int{1},
			want:      1,
			wantFound: true,
		},
		{
			name:      "every number appears once",
			nums:      []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
			wantFound: true,
			anyOnce:   true,
		},
		{
			name:      "empty slice",
			nums:      []int{},
			want:      0,
			wantFound: false,
		},
		{
			name:      "all duplicates",
			nums:      []int{7, 7, 7, 7},
			want:      0,
			wantFound: false,
		},
		{
			name:      "negative unique number",
			nums:      []int{-1, 2, 2, 3, 3},
			want:      -1,
			wantFound: true,
		},
		{
			name:      "zero appears once",
			nums:      []int{0, 1, 1},
			want:      0,
			wantFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, found := SingleNumber(tt.nums)
			if found != tt.wantFound {
				t.Errorf("SingleNumber(%v) found = %v, want %v", tt.nums, found, tt.wantFound)
				return
			}
			if !found {
				// 未找到时必须返回约定值，并且输入里确实没有只出现一次的数字。
				if got != tt.want {
					t.Errorf("SingleNumber(%v) = (%d, %v), want (%d, %v)",
						tt.nums, got, found, tt.want, tt.wantFound)
				}
				if hasNumberAppearingOnce(tt.nums) {
					t.Errorf("SingleNumber(%v) reported not found, but a number appears once", tt.nums)
				}
				return
			}
			// 先确认返回值确实只出现一次。
			if countOccurrences(tt.nums, got) != 1 {
				t.Errorf("SingleNumber(%v) = %d, but it does not appear once", tt.nums, got)
			}
			// 多个候选时不固定期望值；只有唯一答案时才和 want 比较。
			if !tt.anyOnce && got != tt.want {
				t.Errorf("SingleNumber(%v) = (%d, %v), want (%d, %v)",
					tt.nums, got, found, tt.want, tt.wantFound)
			}
		})
	}
}
