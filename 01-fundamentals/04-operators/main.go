package main

import "fmt"

func main() {
	// --- Arithmetic - same as most languages ---
	a, b := 10, 3
	fmt.Println(a+b, a-b, a*b, a/b, a%b) // a/b on ints = integer division (13/3 -> 4, not 4.33)

	// --- No ++ / -- as EXPRESSIONS ---
	// Go only has ++ and -- as STATEMENTS (you can't do `x = y++` or use them in an expression).
	a++
	a--
	fmt.Println(a)

	// --- Comparison ---
	fmt.Println(a == b, a != b, a > b, a < b)

	// --- Logical ---
	t, f := true, false
	fmt.Println(t && f, t || f, !t)

	// --- Bitwise ---
	x, y := 6, 3 // 110, 011 in binary
	fmt.Println(x&y, x|y, x^y, x&^y) // AND, OR, XOR, AND-NOT (Go-specific operator, clears bits)
	fmt.Println(x<<1, x>>1)          // left/right shift

	// --- No ternary operator ---
	// Go deliberately omits `condition ? a : b`. Use an if/else, or for simple
	// cases write a small helper. This is a common stumbling point coming from
	// C-family languages.
	max := a
	if b > a {
		max = b
	}
	fmt.Println("max:", max)

	// --- Operator precedence note ---
	// Standard precedence applies (* and / before + and -), but Go REQUIRES
	// parens be balanced and will not let you mix some types implicitly:
	result := (a + b) * 2
	fmt.Println(result)
}
