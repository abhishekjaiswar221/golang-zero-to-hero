package main

import "fmt"

func main() {
	// --- Basic switch ---
	// Key difference from C/Java/JS: Go does NOT fall through by default.
	// Each case implicitly breaks. Use `fallthrough` explicitly if you want the old behavior.
	day := 3
	switch day {
	case 1:
		fmt.Println("Monday")
	case 2:
		fmt.Println("Tuesday")
	case 3:
		fmt.Println("Wednesday")
	default:
		fmt.Println("Some other day")
	}

	// --- Multiple values per case ---
	switch day {
	case 6, 7:
		fmt.Println("Weekend")
	default:
		fmt.Println("Weekday")
	}

	// --- Switch with no condition at all - this REPLACES long if/else-if chains ---
	// It's idiomatic Go to write this instead of `if/else if/else if/...`.
	score := 85
	switch {
	case score >= 90:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B")
	default:
		fmt.Println("C")
	}

	// --- fallthrough: explicit opt-in to the old C-style behavior ---
	switch 1 {
	case 1:
		fmt.Println("one")
		fallthrough
	case 2:
		fmt.Println("two (reached via fallthrough, not because case matched)")
	case 3:
		fmt.Println("three (NOT printed - fallthrough only goes one level)")
	}

	// --- Type switch - used constantly with interfaces (see folder 06) ---
	// `x.(type)` only works inside a switch statement like this.
	var x interface{} = "hello"
	switch v := x.(type) {
	case int:
		fmt.Println("it's an int:", v)
	case string:
		fmt.Println("it's a string:", v)
	default:
		fmt.Println("unknown type")
	}
}
