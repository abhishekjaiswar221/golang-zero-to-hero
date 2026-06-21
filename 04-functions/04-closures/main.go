package main

import "fmt"

// --- Closures: functions that capture variables from their surrounding scope ---
// makeCounter returns a function. That returned function "closes over" `count`,
// keeping its own private, persistent copy across calls.
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// Closures capturing a loop variable - a classic gotcha.
func makeAdders() []func(int) int {
	var adders []func(int) int
	for i := 0; i < 3; i++ {
		i := i // IMPORTANT: re-declare i inside the loop body to capture a fresh copy.
		// In Go 1.22+, loop variables are per-iteration by default and this line
		// becomes unnecessary - but writing it explicitly still works everywhere
		// and makes the intent obvious regardless of Go version.
		adders = append(adders, func(x int) int {
			return x + i
		})
	}
	return adders
}

func main() {
	counterA := makeCounter()
	counterB := makeCounter() // independent closure - its own `count`

	fmt.Println(counterA()) // 1
	fmt.Println(counterA()) // 2
	fmt.Println(counterA()) // 3
	fmt.Println(counterB()) // 1 - unaffected by counterA's calls

	adders := makeAdders()
	for _, add := range adders {
		fmt.Println(add(10)) // 10, 11, 12 - each closure remembers its own `i`
	}

	// Closures are how you build things like middleware, decorators, and
	// configurable behavior without a class - very common in Go HTTP handlers.
}
