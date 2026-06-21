package main

import (
	"fmt"
	"math"
)

// --- Interfaces: a set of method signatures, nothing else ---
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

// --- THE key idea: interfaces are satisfied IMPLICITLY ---
// Rectangle and Circle never write "implements Shape" anywhere. As soon as a type
// has the right methods, it satisfies the interface automatically. This is
// structural typing, similar in spirit to TypeScript/Python duck typing, but
// checked at compile time.
func describe(s Shape) {
	fmt.Printf("Area: %.2f, Perimeter: %.2f\n", s.Area(), s.Perimeter())
}

func main() {
	shapes := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 5},
	}

	for _, s := range shapes {
		describe(s) // works for BOTH concrete types through the same interface variable
	}

	// --- The empty interface `interface{}` (or its alias `any` since Go 1.18) ---
	// Accepts a value of ANY type - Go's equivalent of "object"/"Object" in other
	// languages. Use sparingly; it throws away compile-time type safety.
	var anything any
	anything = 42
	anything = "now a string"
	anything = Rectangle{Width: 1, Height: 1}
	fmt.Println(anything)

	// --- Why interfaces matter: they let you depend on BEHAVIOR, not concrete types ---
	// This is how Go does polymorphism without classical inheritance - small,
	// focused interfaces (often just 1-2 methods) composed together. The standard
	// library's io.Reader/io.Writer are the canonical example.
}
