package main

import "fmt"

func main() {
	// --- Basic if/else - no parens needed around the condition, braces are MANDATORY ---
	score := 85
	if score >= 90 {
		fmt.Println("A")
	} else if score >= 80 {
		fmt.Println("B")
	} else {
		fmt.Println("C")
	}

	// --- The "if with init statement" idiom - VERY common in Go ---
	// You can run a short statement before the condition, scoped only to the if/else block.
	// This is everywhere in real Go code, especially with error handling:
	//   if err := doSomething(); err != nil { ... }
	if n := compute(); n > 10 {
		fmt.Println("big:", n)
	} else {
		fmt.Println("small:", n)
	}
	// `n` does not exist out here - it was scoped to the if/else above.

	// --- No truthy/falsy values ---
	// Go requires an actual bool expression. `if score {}` would be a compile error,
	// even if score were 0 or 1. This eliminates a common bug class from C/JS/Python.
	isPassing := score >= 50
	if isPassing {
		fmt.Println("passing")
	}
}

func compute() int {
	return 42
}
