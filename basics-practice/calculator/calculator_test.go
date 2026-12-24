package main

import (
	"reflect"
	"testing"
)

func TestCalculatorAdd(t *testing.T) {
	tests := []struct {
		name    string
		nums    []float64
		want    float64
		wantErr bool
	}{
		{name: "two numbers", nums: []float64{1, 2}, want: 3},
		{name: "multiple numbers", nums: []float64{1, 2, 3, 4}, want: 10},
		{name: "negative numbers", nums: []float64{-2, 5}, want: 3},
		{name: "need at least 2 numbers", nums: []float64{1}, wantErr: true},
		{name: "empty input", nums: nil, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Add(tt.nums...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Add(%v) error = %v, wantErr %v", tt.nums, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Add(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestCalculatorSub(t *testing.T) {
	tests := []struct {
		name    string
		nums    []float64
		want    float64
		wantErr bool
	}{
		{name: "two numbers", nums: []float64{10, 3}, want: 7},
		{name: "left to right", nums: []float64{10, 3, 2}, want: 5},
		{name: "need at least 2 numbers", nums: []float64{10}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Sub(tt.nums...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Sub(%v) error = %v, wantErr %v", tt.nums, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Sub(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestCalculatorMul(t *testing.T) {
	tests := []struct {
		name    string
		nums    []float64
		want    float64
		wantErr bool
	}{
		{name: "two numbers", nums: []float64{3, 4}, want: 12},
		{name: "multiple numbers", nums: []float64{2, 3, 4}, want: 24},
		{name: "multiply by zero", nums: []float64{5, 0}, want: 0},
		{name: "need at least 2 numbers", nums: []float64{3}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Mul(tt.nums...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Mul(%v) error = %v, wantErr %v", tt.nums, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Mul(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestCalculatorDiv(t *testing.T) {
	tests := []struct {
		name    string
		nums    []float64
		want    float64
		wantErr bool
	}{
		{name: "two numbers", nums: []float64{8, 2}, want: 4},
		{name: "left to right", nums: []float64{100, 2, 5}, want: 10},
		{name: "division by zero", nums: []float64{8, 0}, wantErr: true},
		{name: "division by zero in the middle", nums: []float64{8, 2, 0}, wantErr: true},
		{name: "need at least 2 numbers", nums: []float64{8}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Div(tt.nums...)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Div(%v) error = %v, wantErr %v", tt.nums, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Div(%v) = %v, want %v", tt.nums, got, tt.want)
			}
		})
	}
}

func TestCalculatorMod(t *testing.T) {
	tests := []struct {
		name    string
		a, b    float64
		want    float64
		wantErr bool
	}{
		{name: "positive remainder", a: 10, b: 3, want: 1},
		{name: "exact division", a: 9, b: 3, want: 0},
		{name: "modulo by zero", a: 10, b: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Mod(tt.a, tt.b)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Mod(%v, %v) error = %v, wantErr %v", tt.a, tt.b, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Mod(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestCalculatorPow(t *testing.T) {
	tests := []struct {
		name      string
		base, exp float64
		want      float64
		wantErr   bool
	}{
		{name: "positive exponent", base: 2, exp: 3, want: 8},
		{name: "zero exponent", base: 5, exp: 0, want: 1},
		{name: "zero base", base: 0, exp: 3, want: 0},
		{name: "negative base", base: -2, exp: 3, want: -8},
		{name: "negative exponent", base: 2, exp: -1, wantErr: true},
		{name: "fractional exponent", base: 4, exp: 0.5, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Pow(tt.base, tt.exp)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Pow(%v, %v) error = %v, wantErr %v", tt.base, tt.exp, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Pow(%v, %v) = %v, want %v", tt.base, tt.exp, got, tt.want)
			}
		})
	}
}

func TestCalculatorHistory(t *testing.T) {
	c := &Calculator{}

	if _, err := c.Add(1, 2); err != nil {
		t.Fatalf("Add(1, 2) unexpected error: %v", err)
	}
	if _, err := c.Div(8, 0); err == nil {
		t.Fatal("Div(8, 0) error = nil, want division by zero")
	}
	if _, err := c.Mul(3, 4); err != nil {
		t.Fatalf("Mul(3, 4) unexpected error: %v", err)
	}

	got := c.History()
	want := []string{"Add[1 2] = 3", "Mul[3 4] = 12"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("History() = %v, want %v", got, want)
	}

	got[0] = "mutated"
	if c.History()[0] != want[0] {
		// History 返回副本，调用方改切片不能影响内部记录。
		t.Errorf("History() returned internal slice, mutation leaked: %v", c.History())
	}
}
