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
type Circle struct {
	Radius float64
}

type Square struct {
	Side float64
}
type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (sq Square) Area() float64 {
	return sq.Side * sq.Side
}
func (sq Square) Perimeter() float64 {
	return (sq.Side + sq.Side) * 2
}

func (t Triangle) Area() float64 {
	s := (t.SideA + t.SideB + t.SideC) / 2
	return math.Sqrt(s * (s - t.SideA) * (s - t.SideB) * (s - t.SideC))
}
func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func (cr7 Circle) Area() float64 {
	return math.Pi * cr7.Radius * cr7.Radius
}
func (cr7 Circle) Perimeter() float64 {
	return 2 * math.Pi * cr7.Radius
}

func PrintSapase() {
	list := []Shape{
		Rectangle{10, 20},
		Circle{10},
		Square{10},
		Triangle{SideA: 4, SideB: 3, SideC: 7},
	}
	for _, s := range list {
		fmt.Printf("1.Area 2.Primeter", s, s.Area(), s.Perimeter())
	}

}
