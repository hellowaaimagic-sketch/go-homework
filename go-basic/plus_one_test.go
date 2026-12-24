package gobasic

import (
	"reflect"
	"testing"
)

func TestPlusOne(t *testing.T) {
	defer recordResult(t, "PlusOne")

	tests := []struct {
		name   string
		digits []int
		want   []int
	}{
		{name: "example 1", digits: []int{1, 2, 3}, want: []int{1, 2, 4}},
		{name: "example 2", digits: []int{4, 3, 2, 1}, want: []int{4, 3, 2, 2}},
		{name: "example 3 all nines", digits: []int{9}, want: []int{1, 0}},
		{name: "empty slice", digits: []int{}, want: []int{1}},
		{name: "nil slice", digits: nil, want: []int{1}},
		{name: "zero", digits: []int{0}, want: []int{1}},
		{name: "single digit no carry", digits: []int{5}, want: []int{6}},
		{name: "last digit carry", digits: []int{1, 9}, want: []int{2, 0}},
		{name: "carry stops in the middle", digits: []int{1, 2, 9}, want: []int{1, 3, 0}},
		{name: "consecutive trailing nines", digits: []int{1, 9, 9}, want: []int{2, 0, 0}},
		{name: "all nines grow one digit", digits: []int{9, 9, 9}, want: []int{1, 0, 0, 0}},
		{name: "leading digit after carry", digits: []int{8, 9, 9}, want: []int{9, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := append([]int(nil), tt.digits...)
			got := PlusOne(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("PlusOne(%v) = %v, want %v", tt.digits, got, tt.want)
			}
		})
	}
}
