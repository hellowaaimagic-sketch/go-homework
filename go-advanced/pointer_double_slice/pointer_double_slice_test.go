package main

import (
	"reflect"
	"testing"
)

func TestDoubleSlice(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{"positive", []int{1, 2, 3, 4, 5}, []int{2, 4, 6, 8, 10}},
		{"with zero and negative", []int{0, -3, 7}, []int{0, -6, 14}},
		{"empty", []int{}, []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			DoubleSlice(&tt.input)
			if !reflect.DeepEqual(tt.input, tt.want) {
				t.Fatalf("DoubleSlice() = %v, want %v", tt.input, tt.want)
			}
		})
	}
}

func TestDoubleSliceNil(t *testing.T) {
	DoubleSlice(nil)

	var s []int
	DoubleSlice(&s)
	if s != nil {
		t.Fatalf("nil slice changed to %v", s)
	}
}
