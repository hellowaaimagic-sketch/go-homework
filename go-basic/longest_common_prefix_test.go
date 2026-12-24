package gobasic

import "testing"

func TestLongestCommonPrefix(t *testing.T) {
	defer recordResult(t, "LongestCommonPrefix")

	tests := []struct {
		name string
		strs []string
		want string
	}{
		{name: "example 1", strs: []string{"flower", "flow", "flight"}, want: "fl"},
		{name: "example 2 no common prefix", strs: []string{"dog", "racecar", "car"}, want: ""},
		{name: "empty slice", strs: []string{}, want: ""},
		{name: "nil slice", strs: nil, want: ""},
		{name: "single string", strs: []string{"alone"}, want: "alone"},
		{name: "single empty string", strs: []string{""}, want: ""},
		{name: "all identical", strs: []string{"same", "same", "same"}, want: "same"},
		{name: "entire first string is prefix", strs: []string{"ab", "abc", "abcd"}, want: "ab"},
		{name: "shortest string is prefix", strs: []string{"abcd", "abc", "ab"}, want: "ab"},
		{name: "common prefix of one character", strs: []string{"apple", "apricot", "apex"}, want: "ap"},
		{name: "empty string among others", strs: []string{"abc", "", "abc"}, want: ""},
		{name: "first string empty", strs: []string{"", "abc"}, want: ""},
		{name: "mismatch at first character", strs: []string{"abc", "bbc"}, want: ""},
		{name: "mismatch in the middle", strs: []string{"interspecies", "interstellar", "interstate"}, want: "inters"},
		{name: "later string shorter than current prefix", strs: []string{"flower", "flow"}, want: "flow"},
		{name: "two strings with full match", strs: []string{"go", "go"}, want: "go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LongestCommonPrefix(tt.strs); got != tt.want {
				t.Errorf("LongestCommonPrefix(%q) = %q, want %q", tt.strs, got, tt.want)
			}
		})
	}
}
