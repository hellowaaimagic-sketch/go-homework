package gobasic

import (
	"reflect"
	"testing"
)

func cloneIntervals(intervals [][]int) [][]int {
	if intervals == nil {
		return nil
	}
	out := make([][]int, len(intervals))
	for i, iv := range intervals {
		out[i] = append([]int(nil), iv...)
	}
	return out
}

func TestMergeIntervals(t *testing.T) {
	defer recordResult(t, "MergeIntervals")

	tests := []struct {
		name      string
		intervals [][]int
		want      [][]int
	}{
		{name: "example 1", intervals: [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}, want: [][]int{{1, 6}, {8, 10}, {15, 18}}},
		{name: "example 2 touching intervals", intervals: [][]int{{1, 4}, {4, 5}}, want: [][]int{{1, 5}}},
		{name: "empty slice", intervals: [][]int{}, want: [][]int{}},
		{name: "nil slice", intervals: nil, want: [][]int{}},
		{name: "single interval", intervals: [][]int{{1, 4}}, want: [][]int{{1, 4}}},
		{name: "already sorted no overlap", intervals: [][]int{{1, 2}, {3, 4}, {5, 6}}, want: [][]int{{1, 2}, {3, 4}, {5, 6}}},
		{name: "unsorted overlapping", intervals: [][]int{{1, 4}, {0, 4}}, want: [][]int{{0, 4}}},
		{name: "fully contained", intervals: [][]int{{1, 4}, {2, 3}}, want: [][]int{{1, 4}}},
		{name: "all merge into one", intervals: [][]int{{1, 4}, {2, 5}, {3, 6}}, want: [][]int{{1, 6}}},
		{name: "identical intervals", intervals: [][]int{{1, 3}, {1, 3}, {1, 3}}, want: [][]int{{1, 3}}},
		{name: "same start different ends", intervals: [][]int{{1, 4}, {1, 5}}, want: [][]int{{1, 5}}},
		{name: "reverse sorted", intervals: [][]int{{8, 10}, {2, 6}, {1, 3}}, want: [][]int{{1, 6}, {8, 10}}},
		{name: "gap of one between intervals", intervals: [][]int{{1, 2}, {3, 4}}, want: [][]int{{1, 2}, {3, 4}}},
		{name: "point intervals overlap", intervals: [][]int{{1, 1}, {1, 1}}, want: [][]int{{1, 1}}},
		{name: "negative numbers", intervals: [][]int{{-3, -1}, {-2, 1}, {2, 4}}, want: [][]int{{-3, 1}, {2, 4}}},
		{name: "later interval extends farther", intervals: [][]int{{1, 10}, {2, 3}, {4, 12}}, want: [][]int{{1, 12}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := cloneIntervals(tt.intervals)
			got := MergeIntervals(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MergeIntervals(%v) = %v, want %v", tt.intervals, got, tt.want)
			}
		})
	}
}
