package main

import (
	"math"
	"testing"
)

var (
	_ Shape = Rectangle{}
	_ Shape = Circle{}
)

func TestRectangle(t *testing.T) {
	r := Rectangle{width: 8, height: 10}
	if got := r.Area(); got != 80 {
		t.Errorf("Rectangle.Area() = %v, want 80", got)
	}
	if got := r.Perimeter(); got != 36 {
		t.Errorf("Rectangle.Perimeter() = %v, want 36", got)
	}
}

func TestCircle(t *testing.T) {
	c := Circle{radius: 20}
	wantArea := math.Pi * 400
	wantPerimeter := math.Pi * 40
	if got := c.Area(); math.Abs(got-wantArea) > 1e-9 {
		t.Errorf("Circle.Area() = %v, want %v", got, wantArea)
	}
	if got := c.Perimeter(); math.Abs(got-wantPerimeter) > 1e-9 {
		t.Errorf("Circle.Perimeter() = %v, want %v", got, wantPerimeter)
	}
}

func TestShapeInterface(t *testing.T) {
	shapes := []Shape{Rectangle{width: 3, height: 4}, Circle{radius: 1}}
	if got := shapes[0].Area(); got != 12 {
		t.Errorf("shapes[0].Area() = %v, want 12", got)
	}
	if got := shapes[1].Perimeter(); math.Abs(got-2*math.Pi) > 1e-9 {
		t.Errorf("shapes[1].Perimeter() = %v, want %v", got, 2*math.Pi)
	}
}
