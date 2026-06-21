package main

import "fmt"

// Package-level constants - note: NO `:=` allowed here, only `const`/`var` with `=`.
const AppName = "RoadmapApp"

// Grouped constant block - idiomatic for related values.
const (
	StatusActive   = "active"
	StatusInactive = "inactive"
)

// --- iota: Go's auto-incrementing constant generator ---
// iota starts at 0 in each `const` block and increments by one per line.
// This is Go's idiomatic replacement for "enums" (Go has no native enum type).
type Weekday int

const (
	Sunday Weekday = iota // 0
	Monday                // 1 (repeats the expression from above implicitly)
	Tuesday               // 2
	Wednesday             // 3
	Thursday              // 4
	Friday                // 5
	Saturday              // 6
)

// iota with a skip/expression - common for bit flags.
const (
	_  = iota             // skip 0
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB = 1 << (10 * iota) // 1 << 20
	GB = 1 << (10 * iota) // 1 << 30
)

func main() {
	fmt.Println(AppName, StatusActive)

	day := Wednesday
	fmt.Println("Day number:", day) // prints 3 - it's just an int underneath

	fmt.Println("1 MB =", MB, "bytes")

	// Constants are untyped by default unless you give them an explicit type,
	// which lets them be used flexibly across numeric types:
	const Pi = 3.14159
	var radius float32 = 2
	var area float64 = Pi * float64(radius) * float64(radius)
	fmt.Println(area)
}

// Bonus: implementing String() lets you print the Weekday name instead of a number.
// This is the standard Go pattern for "enum to string" - covered fully in folder 06.
func (d Weekday) String() string {
	names := [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	return names[d]
}
