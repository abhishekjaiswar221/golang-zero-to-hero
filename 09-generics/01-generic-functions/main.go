package main

import "fmt"

// --- Generics (Go 1.18+): write one function that works over multiple types,
// WITHOUT giving up compile-time type safety (unlike using `any` everywhere). ---

// [T any] declares a TYPE PARAMETER named T, constrained to `any` (no restriction).
func PrintSlice[T any](items []T) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// A constraint narrower than `any`: T must be a type that supports comparison operators.
// `comparable` is a built-in constraint (needed for map keys, == / !=).
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// Custom constraint using a union of types - T must be ONE of these numeric types.
type Number interface {
	int | int64 | float64
}

func Sum[T Number](nums []T) T {
	var total T
	for _, n := range nums {
		total += n
	}
	return total
}

func main() {
	PrintSlice([]int{1, 2, 3})
	PrintSlice([]string{"a", "b", "c"})

	fmt.Println(Contains([]int{1, 2, 3}, 2))         // true
	fmt.Println(Contains([]string{"x", "y"}, "z"))  // false

	fmt.Println(Sum([]int{1, 2, 3}))           // 6
	fmt.Println(Sum([]float64{1.5, 2.5}))      // 4.0

	// Type arguments are usually INFERRED from the call - you rarely need to
	// write Sum[int](...) explicitly, though you can if inference is ambiguous.

	// Before generics, this kind of code required either code duplication per
	// type, or using `any` + runtime type assertions (slower, no compile-time safety).
}
