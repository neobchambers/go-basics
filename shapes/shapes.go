package shapes

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4 * s.Side
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (t Triangle) Area() float64 {
	a, b, c := t.SideA, t.SideB, t.SideC

	if a <= 0 || b <= 0 || c <= 0 ||
		a+b <= c || a+c <= b || b+c <= a {
		return 0
	}

	s := (a + b + c) / 2

	return math.Sqrt(s * (s - a) * (s - b) * (s - c))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func Run() {
	figures := []Shape{
		Rectangle{Width: 4, Height: 3},
		Circle{Radius: 1},
		Square{Side: 2},
		Triangle{SideA: 3, SideB: 4, SideC: 5},
	}

	for _, figure := range figures {
		switch figure.(type) {
		case Rectangle:
			printShape("Rectangle", figure)
		case Circle:
			printShape("Circle", figure)
		case Square:
			printShape("Square", figure)
		case Triangle:
			printShape("Triangle", figure)
		}
	}
}

func printShape(name string, shape Shape) {
	fmt.Printf("%-12s area: %.2f   perimeter: %.2f\n",
		name, shape.Area(), shape.Perimeter())
}
