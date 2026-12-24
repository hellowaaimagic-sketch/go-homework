package main

import (
	"reflect"
	"testing"
)

func TestCalculatorEval(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		want    float64
		wantErr bool
	}{
		{name: "addition", expr: "1+2", want: 3},
		{name: "precedence without parentheses", expr: "1+2*3", want: 7},
		{name: "parentheses change order", expr: "(1+2)*3", want: 9},
		{name: "nested parentheses", expr: "((2+3)*4)-5", want: 15},
		{name: "spaces", expr: " (1 + 2) * 3 ", want: 9},
		{name: "unary minus", expr: "-3+5", want: 2},
		{name: "unary minus with parentheses", expr: "-(1+2)", want: -3},
		{name: "decimal", expr: "1.5*2", want: 3},
		{name: "division", expr: "8/2", want: 4},
		{name: "modulo", expr: "10%3", want: 1},
		{name: "power", expr: "2^3", want: 8},
		{name: "right associative power", expr: "2^3^2", want: 512},
		{name: "unary minus before power", expr: "-2^2", want: -4},
		{name: "division by zero", expr: "8/0", wantErr: true},
		{name: "modulo by zero", expr: "10%0", wantErr: true},
		{name: "negative exponent", expr: "2^-1", wantErr: true},
		{name: "empty expression", expr: "", wantErr: true},
		{name: "only spaces", expr: "   ", wantErr: true},
		{name: "missing closing parenthesis", expr: "(1+2", wantErr: true},
		{name: "missing opening parenthesis", expr: "1+2)", wantErr: true},
		{name: "trailing operator", expr: "1+", wantErr: true},
		{name: "invalid character", expr: "1+a", wantErr: true},
		{name: "empty parentheses", expr: "()", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Calculator{}
			got, err := c.Eval(tt.expr)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Eval(%q) error = %v, wantErr %v", tt.expr, err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Eval(%q) = %v, want %v", tt.expr, got, tt.want)
			}
		})
	}
}

func TestCalculatorEvalHistory(t *testing.T) {
	c := &Calculator{}

	if _, err := c.Eval("(1+2)*3"); err != nil {
		t.Fatalf("Eval(\"(1+2)*3\") unexpected error: %v", err)
	}
	if _, err := c.Eval("8/0"); err == nil {
		t.Fatal("Eval(\"8/0\") error = nil, want division by zero")
	}
	if _, err := c.Add(1, 2); err != nil {
		t.Fatalf("Add(1, 2) unexpected error: %v", err)
	}

	got := c.History()
	want := []string{"Eval[(1+2)*3] = 9", "Add[1 2] = 3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("History() = %v, want %v", got, want)
	}
}
