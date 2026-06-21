package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	s := "  Hello, Go World!  "

	// --- strings package: the toolbox you'll reach for constantly ---
	fmt.Println(strings.TrimSpace(s))
	fmt.Println(strings.ToUpper(s))
	fmt.Println(strings.ToLower(s))
	fmt.Println(strings.Contains(s, "Go"))
	fmt.Println(strings.Replace(s, "Go", "Golang", 1)) // 1 = max replacements, -1 = all
	fmt.Println(strings.Split("a,b,c", ","))            // -> []string{"a", "b", "c"}
	fmt.Println(strings.Join([]string{"x", "y", "z"}, "-")) // -> "x-y-z"
	fmt.Println(strings.HasPrefix("filename.go", "file"))
	fmt.Println(strings.HasSuffix("filename.go", ".go"))
	fmt.Println(strings.Fields("  multiple   spaces  here ")) // splits on whitespace, drops empties

	// --- strings.Builder: efficient string concatenation in a loop ---
	// Using + in a loop reallocates a new string every time - O(n^2) for n appends.
	// Builder avoids that, similar to StringBuilder in Java or io.StringIO elsewhere.
	var b strings.Builder
	for i := 0; i < 3; i++ {
		b.WriteString("go ")
	}
	fmt.Println(b.String())

	// --- strconv: converting between strings and other types ---
	// Go does NOT auto-convert "42" to 42 - always explicit, and conversions
	// from strings can FAIL (e.g. parsing "abc" as a number), hence the error return.
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)

	n2, err := strconv.Atoi("not a number")
	fmt.Println(n2, err) // 0, an error - check it before trusting n2!

	str := strconv.Itoa(100) // int -> string
	fmt.Println(str + "!")

	f, _ := strconv.ParseFloat("3.14", 64)
	fmt.Println(f)

	boolVal, _ := strconv.ParseBool("true")
	fmt.Println(boolVal)
}
