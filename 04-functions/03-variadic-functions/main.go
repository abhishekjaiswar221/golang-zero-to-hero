package main

import "fmt"

// --- Variadic functions: `...Type` lets the caller pass any number of arguments ---
// Inside the function, `nums` is just a regular []int slice.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Variadic param must be LAST in the parameter list - same rule as most languages.
func logMessage(level string, parts ...string) {
	fmt.Print("[" + level + "] ")
	for _, p := range parts {
		fmt.Print(p, " ")
	}
	fmt.Println()
}

func main() {
	fmt.Println(sum())          // 0 - calling with no args at all is fine
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(1, 2, 3, 4, 5))

	// --- Spreading an existing slice into a variadic call with `...` ---
	nums := []int{10, 20, 30}
	fmt.Println(sum(nums...)) // without the trailing ..., this would be a type error

	logMessage("INFO", "server", "started", "on", "port", "8080")

	// fmt.Println itself is variadic - that's why fmt.Println(a, b, c) works for any count.
}
