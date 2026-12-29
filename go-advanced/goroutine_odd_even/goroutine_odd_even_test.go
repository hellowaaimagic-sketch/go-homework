package main

import (
	"reflect"
	"testing"
)

func TestOddNumbers(t *testing.T) {
	want := []int{1, 3, 5, 7, 9}
	if got := oddNumbers(); !reflect.DeepEqual(got, want) {
		t.Fatalf("oddNumbers() = %v, want %v", got, want)
	}
}

func TestEvenNumbers(t *testing.T) {
	want := []int{2, 4, 6, 8, 10}
	if got := evenNumbers(); !reflect.DeepEqual(got, want) {
		t.Fatalf("evenNumbers() = %v, want %v", got, want)
	}
}
