package main

import (
	"bytes"
	"testing"
)

func TestPrintOdd(t *testing.T) {
	var buf bytes.Buffer
	printOdd(&buf)

	want := "odd => 1\nodd => 3\nodd => 5\nodd => 7\nodd => 9\n"
	if buf.String() != want {
		t.Fatalf("printOdd() = %q, want %q", buf.String(), want)
	}
}

func TestPrintEven(t *testing.T) {
	var buf bytes.Buffer
	printEven(&buf)

	want := "even => 2\neven => 4\neven => 6\neven => 8\neven => 10\n"
	if buf.String() != want {
		t.Fatalf("printEven() = %q, want %q", buf.String(), want)
	}
}
