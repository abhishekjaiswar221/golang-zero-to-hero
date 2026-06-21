package main

import "fmt"

func main() {
	// --- Slices: the workhorse data structure in Go ---
	// A slice is a small struct (under the hood) with: a pointer to backing array,
	// a length, and a capacity. This is why slices are resizable while arrays aren't.

	// nil slice (zero value) vs empty slice - both have len 0, but nil one has no backing array
	var s1 []int          // nil slice
	s2 := []int{}         // empty, non-nil slice
	fmt.Println(s1 == nil, s2 == nil, len(s1), len(s2))

	// Slice literal
	nums := []int{1, 2, 3}
	fmt.Println(nums)

	// --- append: the primary way to grow a slice ---
	// append MAY return a new backing array if capacity is exceeded - that's why
	// you ALWAYS reassign the result: `nums = append(nums, x)`, never ignore it.
	nums = append(nums, 4, 5)
	fmt.Println(nums, len(nums), cap(nums))

	// --- make(): pre-allocate a slice with a given length (and optional capacity) ---
	scores := make([]int, 3)    // [0, 0, 0], len=3, cap=3
	scores2 := make([]int, 0, 5) // len=0, cap=5 - good when you know roughly how many appends are coming
	fmt.Println(scores, scores2, cap(scores2))

	// --- Slicing syntax: s[low:high] - half-open range, like Python ---
	letters := []string{"a", "b", "c", "d", "e"}
	fmt.Println(letters[1:3]) // ["b", "c"] - index 1 up to (not including) 3
	fmt.Println(letters[:2])  // ["a", "b"]
	fmt.Println(letters[3:])  // ["d", "e"]

	// --- IMPORTANT GOTCHA: a slice expression shares the SAME backing array ---
	original := []int{1, 2, 3, 4, 5}
	sub := original[1:3]
	sub[0] = 99
	fmt.Println(original) // [1 99 3 4 5] - mutating sub mutated original too!
	// This is the #1 slice bug for newcomers. If you need an independent copy,
	// use copy() or append([]int{}, original...).

	// --- copy(): explicit, safe duplication ---
	dst := make([]int, len(original))
	copy(dst, original)
	dst[0] = -1
	fmt.Println(original, dst) // original untouched this time

	// --- 2D slices (slice of slices) - Go has no native multi-dim arrays for this use case ---
	grid := make([][]int, 3)
	for i := range grid {
		grid[i] = make([]int, 3)
	}
	grid[1][1] = 5
	fmt.Println(grid)
}
