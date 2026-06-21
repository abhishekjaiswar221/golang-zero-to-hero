package main

import "fmt"

func main() {
	// --- Maps: Go's hash table, key-value pairs ---
	// map[KeyType]ValueType. Keys must be "comparable" (==/!= must work on them) -
	// so no slices or maps as keys, but structs/arrays/strings/numbers are fine.

	// nil map - reading is safe (returns zero value), but WRITING panics!
	var nilMap map[string]int
	fmt.Println(nilMap["missing"]) // 0, safe
	// nilMap["x"] = 1 // <- this would panic: "assignment to entry in nil map"

	// make() creates a usable, writable map
	ages := make(map[string]int)
	ages["Alice"] = 30
	ages["Bob"] = 25
	fmt.Println(ages)

	// Map literal
	capitals := map[string]string{
		"India": "Delhi",
		"Japan":  "Tokyo",
	}
	fmt.Println(capitals)

	// --- The "comma ok" idiom: distinguishing "missing key" from "value is zero" ---
	// ages["Charlie"] doesn't exist - without this idiom you can't tell that apart
	// from a key that's explicitly set to 0.
	age, ok := ages["Charlie"]
	fmt.Println(age, ok) // 0 false

	age2, ok2 := ages["Alice"]
	fmt.Println(age2, ok2) // 30 true

	// --- Deleting a key ---
	delete(ages, "Bob")
	fmt.Println(ages)

	// --- Iterating - ORDER IS NOT GUARANTEED ---
	// Go deliberately randomizes map iteration order to stop people relying on it.
	// If you need sorted output, sort the keys yourself (see folder 10, "sort" package).
	for name, a := range capitals {
		fmt.Println(name, "->", a)
	}

	// --- len() works on maps too ---
	fmt.Println("number of capitals known:", len(capitals))

	// --- Maps as a quick "set" (no built-in set type in Go) ---
	seen := map[string]bool{}
	words := []string{"go", "is", "fun", "go"}
	for _, w := range words {
		seen[w] = true
	}
	fmt.Println(len(seen)) // 3 unique words - the idiomatic "set" pattern
}
