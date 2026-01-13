package shapes

import "math"

// Define a Shape interface with methods:
// - Area() float64
// - Perimeter() float64
// - Name() string
type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

// Implement these types that satisfy Shape:
// - Circle (radius)
// - Rectangle (width, height)
// - Triangle (a, b, c sides)
type Circle struct {
	name   string
	radius float64
}

func (c *Circle) Area() float64 {
	return math.Pow(c.radius, 2)
}

func (c *Circle) Perimeter() float64 {
	return c.radius * 2
}
func (c *Circle) Name() string {
	return c.name
}

// Rectangle
type Rectangle struct {
	name            string
	length, breadth float64
}

func (r *Rectangle) Area() float64 {
	return r.length * r.breadth
}

func (r *Rectangle) Perimeter() float64 {
	return 2 * (r.breadth + r.length)
}
func (r *Rectangle) Name() string {
	return r.name
}

// Function that works with any Shape
//func PrintShapeInfo(s Shape)

// Function that calculates total area of multiple shapes
//func TotalArea(shapes []Shape) float64

// Function that finds the largest shape by area
func LargestShape(shapes []Shape) Shape {
	var area float64
	var index = 0
	for ind, shape := range shapes {
		if area < shape.Area() {
			area = shape.Area()
			index = ind
		}
	}
	return shapes[index]
}
