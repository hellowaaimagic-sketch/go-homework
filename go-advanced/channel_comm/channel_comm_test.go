package main

import (
	"reflect"
	"testing"
)

func TestProduce(t *testing.T) {
	ch := make(chan int)
	go produce(ch, 10)

	var got []int
	for v := range ch {
		got = append(got, v)
	}

	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("produce() sent %v, want %v", got, want)
	}
}

func TestProduceZero(t *testing.T) {
	ch := make(chan int)
	go produce(ch, 0)

	if _, ok := <-ch; ok {
		t.Fatal("produce(0) sent an unexpected value")
	}
}
