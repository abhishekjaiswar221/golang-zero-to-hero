package main

import "fmt"

func main() {
	// --- Arrays: FIXED size, part of the type itself ---
	// [3]int and [5]int are literally different types - you can't resize an array,
	// and you can't pass a [3]int where a [5]int is expected.
	var nums [3]int // zero value: [0, 0, 0]
	nums[0] = 10
	nums[1] = 20
	nums[2] = 30
	fmt.Println(nums, len(nums))

	// Array literal
	primes := [5]int{2, 3, 5, 7, 11}
	fmt.Println(primes)

	// Let the compiler count the size with `...`
	fruits := [...]string{"apple", "banana", "cherry"}
	fmt.Println(fruits, len(fruits))

	// --- Arrays are VALUE types - copying one copies ALL the data ---
	a := [3]int{1, 2, 3}
	b := a    // full copy happens here
	b[0] = 99
	fmt.Println(a, b) // a is unaffected - this is a Go-specific gotcha coming from
	// languages where arrays/lists are reference types by default.

	// In practice: you will almost always use SLICES (next lesson), not arrays
	// directly. Arrays exist mainly as the backing concept slices build on, and
	// for cases needing fixed-size guarantees (e.g. a SHA-256 hash is [32]byte).
}
