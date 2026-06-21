package main

import "fmt"

func main() {
	// --- Declaring variables ---

	// `var name type = value` is the full form.
	var age int = 30

	// Go can infer the type from the value - very common in practice.
	var name = "Abhishek"

	// `:=` is short variable declaration. ONLY works inside functions
	// (not at package level). This is what you'll use 90% of the time.
	city := "Delhi"

	fmt.Println(age, name, city)

	// --- Zero values: Go has NO concept of "undefined" or "null" for primitives ---
	// Every declared-but-unassigned variable gets a sensible default automatically:
	var i int        // 0
	var f float64     // 0.0
	var s string      // "" (empty string, not nil!)
	var b bool        // false
	fmt.Println(i, f, s, b)

	// --- Basic types ---
	// Integers: int8/16/32/64, uint8/16/32/64, and plain int/uint
	// (int/uint are 64-bit on modern platforms - use plain `int` unless you
	// specifically need a fixed width, e.g. for binary protocols).
	var port int32 = 8080

	// Floats: float32, float64 (default for literals like 3.14 is float64)
	var pi float64 = 3.14159

	// byte is an alias for uint8 (used for raw binary data)
	var b1 byte = 'A'

	// rune is an alias for int32 and represents a single Unicode code point.
	// Go strings are UTF-8 byte sequences, NOT arrays of characters - this
	// matters the moment you touch non-ASCII text.
	var r rune = '世'

	fmt.Println(port, pi, b1, r)

	// --- Type conversion is EXPLICIT, always ---
	// Unlike many languages, Go never silently converts between numeric types.
	var x int = 10
	var y float64 = float64(x) / 3 // must convert manually
	fmt.Println(y)

	// --- Multiple assignment ---
	a, c := 1, 2
	a, c = c, a // swap, no temp variable needed
	fmt.Println(a, c)

	// --- Strings ---
	greeting := "Hello, " + name // string concatenation with +
	fmt.Println(greeting)
	fmt.Println(len(greeting)) // len() returns BYTE length, not character count

	// --- Type inference quirk worth knowing ---
	// `:=` with an untyped constant infers a default type:
	count := 42      // inferred as int
	ratio := 3.14     // inferred as float64
	fmt.Printf("%T %T\n", count, ratio) // %T prints the type - handy for debugging
}
