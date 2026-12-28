package main

import "testing"

func TestPointerAdd(t *testing.T) {
	tests := []struct {
		name  string
		input int
		want  int
	}{
		{"positive", 1, 11},
		{"zero", 0, 10},
		{"negative", -15, -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			PointerAdd(&tt.input)
			if tt.input != tt.want {
				t.Fatalf("PointerAdd(%d) = %d, want %d", tt.input-10, tt.input, tt.want)
			}
		})
	}
}

func TestPointerAddNil(t *testing.T) {
	PointerAdd(nil)
}
