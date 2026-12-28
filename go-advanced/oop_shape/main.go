package main

import "fmt"

func main() {
	shapeCol := []Shape{
		Rectangle{
			width:  8,
			height: 10,
		},
		Circle{
			radius: 20,
		},
	}

	for _, s := range shapeCol {
		fmt.Println("area =>", s.Area(), " and perimeter =>", s.Perimeter())
	}
}
