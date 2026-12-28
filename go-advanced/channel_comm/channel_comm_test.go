package main

import (
	"bytes"
	"testing"
)

func TestProduceConsume(t *testing.T) {
	ch := make(chan int)
	go produce(ch, 10)

	var buf bytes.Buffer
	consume(ch, &buf)

	want := "1\n2\n3\n4\n5\n6\n7\n8\n9\n10\n"
	if buf.String() != want {
		t.Fatalf("consume() = %q, want %q", buf.String(), want)
	}
}

func TestProduceZero(t *testing.T) {
	ch := make(chan int)
	go produce(ch, 0)

	var buf bytes.Buffer
	consume(ch, &buf)

	if buf.Len() != 0 {
		t.Fatalf("consume() = %q, want empty", buf.String())
	}
}
