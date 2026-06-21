package main

import "fmt"

// Basic function: name, params (type AFTER name - opposite of C/Java), return type.
func add(a int, b int) int {
	return a + b
}

// Consecutive params of the same type can share one type declaration.
func multiply(a, b int) int {
	return a * b
}

// --- Multiple return values - used EVERYWHERE in Go, especially for errors ---
// This is one of the biggest day-one differences from most other languages.
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide %d by zero", a)
	}
	return a / b, nil
}

func main() {
	fmt.Println(add(2, 3))
	fmt.Println(multiply(2, 3))

	// The standard pattern for consuming a (value, error) return:
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("result:", result)
	}

	// Deliberately trigger the error path
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("error:", err)
	}

	// Functions are values too - can be assigned, passed around
	var op func(int, int) int = add
	fmt.Println(op(5, 5))
}
