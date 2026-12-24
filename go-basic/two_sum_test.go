package gobasic

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	defer recordResult(t, "TwoSum")

	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{name: "example 1", nums: []int{2, 7, 11, 15}, target: 9, want: []int{0, 1}},
		{name: "example 2", nums: []int{3, 2, 4}, target: 6, want: []int{1, 2}},
		{name: "example 3 same value twice", nums: []int{3, 3}, target: 6, want: []int{0, 1}},
		{name: "empty slice", nums: []int{}, target: 0, want: []int{}},
		{name: "nil slice", nums: nil, target: 0, want: []int{}},
		{name: "single element", nums: []int{1}, target: 1, want: []int{}},
		{name: "no solution", nums: []int{1, 2, 3}, target: 100, want: []int{}},
		{name: "answer not at start", nums: []int{1, 2, 3}, target: 5, want: []int{1, 2}},
		{name: "first and last", nums: []int{1, 5, 3, 8}, target: 9, want: []int{0, 3}},
		{name: "zeros sum to zero", nums: []int{0, 4, 3, 0}, target: 0, want: []int{0, 3}},
		{name: "negative numbers", nums: []int{-1, -2, -3, -4, -5}, target: -8, want: []int{2, 4}},
		{name: "mixed signs", nums: []int{-3, 4, 3, 90}, target: 0, want: []int{0, 2}},
		{name: "duplicates that are not the pair", nums: []int{1, 5, 1, 5}, target: 10, want: []int{1, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := append([]int(nil), tt.nums...)
			got := TwoSum(input, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("TwoSum(%v, %d) = %v, want %v", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
