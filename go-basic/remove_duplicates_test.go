package gobasic

import (
	"reflect"
	"testing"
)

func TestRemoveDuplicates(t *testing.T) {
	defer recordResult(t, "RemoveDuplicates")

	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{name: "example 1", nums: []int{1, 1, 2}, want: []int{1, 2}},
		{name: "example 2", nums: []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}, want: []int{0, 1, 2, 3, 4}},
		{name: "empty slice", nums: []int{}, want: []int{}},
		{name: "nil slice", nums: nil, want: []int{}},
		{name: "single element", nums: []int{7}, want: []int{7}},
		{name: "all unique", nums: []int{1, 2, 3, 4}, want: []int{1, 2, 3, 4}},
		{name: "all duplicates", nums: []int{5, 5, 5, 5}, want: []int{5}},
		{name: "two identical", nums: []int{3, 3}, want: []int{3}},
		{name: "two different", nums: []int{1, 2}, want: []int{1, 2}},
		{name: "duplicates only at start", nums: []int{1, 1, 1, 2, 3}, want: []int{1, 2, 3}},
		{name: "duplicates only at end", nums: []int{1, 2, 3, 3, 3}, want: []int{1, 2, 3}},
		{name: "duplicates in the middle", nums: []int{1, 2, 2, 2, 3}, want: []int{1, 2, 3}},
		{name: "zero appears more than once", nums: []int{0, 0, 0, 1}, want: []int{0, 1}},
		{name: "negative numbers", nums: []int{-3, -3, -1, -1, 0, 2, 2}, want: []int{-3, -1, 0, 2}},
		{name: "all negative unique", nums: []int{-5, -4, -1}, want: []int{-5, -4, -1}},
		{name: "long run then new value", nums: []int{8, 8, 8, 8, 8, 9}, want: []int{8, 9}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := append([]int(nil), tt.nums...)
			gotK := RemoveDuplicates(input)
			if gotK != len(tt.want) {
				t.Errorf("RemoveDuplicates(%v) = %d, want %d", tt.nums, gotK, len(tt.want))
				return
			}
			if gotK < 0 || gotK > len(input) {
				t.Errorf("RemoveDuplicates(%v) = %d, length out of range for input len %d", tt.nums, gotK, len(input))
				return
			}
			// 只比较前 k 位；k 之后的元素可以忽略。
			got := append([]int{}, input[:gotK]...)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveDuplicates(%v) prefix = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}
