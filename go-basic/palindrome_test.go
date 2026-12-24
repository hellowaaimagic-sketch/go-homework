package gobasic

import "testing"

func TestIsPalindrome(t *testing.T) {
	defer recordResult(t, "IsPalindrome")

	tests := []struct {
		name string
		x    int
		want bool
	}{
		{name: "odd-length palindrome", x: 121, want: true},
		{name: "not a palindrome", x: 123, want: false},
		{name: "even-length palindrome", x: 1221, want: true},
		{name: "even-length not palindrome", x: 1231, want: false},
		{name: "longer odd-length palindrome", x: 12321, want: true},
		{name: "single digit", x: 7, want: true},
		{name: "zero", x: 0, want: true},
		{name: "negative number", x: -121, want: false},
		{name: "negative single digit", x: -1, want: false},
		{name: "trailing zero", x: 10, want: false},
		{name: "trailing zeros", x: 100, want: false},
		{name: "large palindrome", x: 1000000001, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsPalindrome(tt.x); got != tt.want {
				t.Errorf("IsPalindrome(%d) = %v, want %v", tt.x, got, tt.want)
			}
		})
	}
}
