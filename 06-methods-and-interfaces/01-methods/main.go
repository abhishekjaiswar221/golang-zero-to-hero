package main

import "fmt"

type Rectangle struct {
	Width, Height float64
}

// --- Method with a VALUE receiver ---
// `(r Rectangle)` is the receiver - this reads as "Area is a method on Rectangle".
// Value receivers get a COPY of the struct - fine for read-only methods.
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// --- Method with a POINTER receiver ---
// Needed whenever the method must MUTATE the receiver (same value-vs-pointer
// rule as function parameters from folder 05).
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// Methods can be defined on ANY named type, not just structs.
type Celsius float64

func (c Celsius) ToFahrenheit() float64 {
	return float64(c)*9/5 + 32
}

func main() {
	rect := Rectangle{Width: 3, Height: 4}
	fmt.Println(rect.Area()) // 12

	rect.Scale(2) // Go automatically takes &rect here because Scale has a pointer receiver
	fmt.Println(rect.Width, rect.Height) // 6, 8 - mutation worked

	temp := Celsius(25)
	fmt.Println(temp.ToFahrenheit())

	// --- Rule of thumb: be CONSISTENT within a type ---
	// If ANY method on a type needs a pointer receiver, make ALL its methods pointer
	// receivers, even the read-only ones. Mixing them is a common source of confusion
	// about whether mutations are visible.
}
