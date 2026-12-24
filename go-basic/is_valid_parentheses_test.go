package gobasic

import "testing"

func TestIsValidParentheses(t *testing.T) {
	defer recordResult(t, "IsValidParentheses")

	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "empty string", s: "", want: true},
		{name: "single pair parentheses", s: "()", want: true},
		{name: "single pair brackets", s: "[]", want: true},
		{name: "single pair braces", s: "{}", want: true},
		{name: "sequential pairs", s: "()[]{}", want: true},
		{name: "nested pair", s: "([])", want: true},
		{name: "nested mixed", s: "{[()]}", want: true},
		{name: "deeply nested", s: "(((())))", want: true},
		{name: "mismatched types", s: "(]", want: false},
		{name: "interleaved mismatch", s: "([)]", want: false},
		{name: "wrong close order", s: ")(", want: false},
		{name: "starts with closing", s: "]", want: false},
		{name: "only opening", s: "(", want: false},
		{name: "extra opening", s: "(()", want: false},
		{name: "extra closing", s: "())", want: false},
		{name: "unmatched leftover opening", s: "([]", want: false},
		{name: "nested then extra close", s: "{[]}}", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsValidParentheses(tt.s); got != tt.want {
				t.Errorf("IsValidParentheses(%q) = %v, want %v", tt.s, got, tt.want)
			}
		})
	}
}
