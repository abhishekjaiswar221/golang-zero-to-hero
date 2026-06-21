package main

import "fmt"

// --- Why pointers matter in Go ---
// Go passes EVERYTHING by value by default - including structs. If a function
// takes a struct (not a pointer to one), it gets its own full copy, and changes
// inside the function never affect the caller's original.
type Account struct {
	Balance float64
}

// This does NOT change the caller's account - `a` is a local copy.
func depositWrong(a Account, amount float64) {
	a.Balance += amount
}

// This DOES change the caller's account - `a` is a pointer to the original.
func depositCorrect(a *Account, amount float64) {
	a.Balance += amount // Go auto-dereferences: no need to write (*a).Balance
}

func main() {
	// --- & and * - the only two operators you need ---
	x := 10
	p := &x // p is a *int, holding the memory address of x
	fmt.Println(p)   // prints an address like 0xc0000140a0
	fmt.Println(*p)  // *p DEREFERENCES the pointer - "the value p points to" -> 10

	*p = 20 // modifies x THROUGH the pointer
	fmt.Println(x) // 20

	// --- Pointer to a struct ---
	acc := Account{Balance: 100}

	depositWrong(acc, 50)
	fmt.Println(acc.Balance) // still 100 - the copy inside depositWrong was thrown away

	depositCorrect(&acc, 50)
	fmt.Println(acc.Balance) // 150 - actually changed

	// --- new(): allocates a zero-valued T and returns *T ---
	balancePtr := new(float64)
	*balancePtr = 99.5
	fmt.Println(*balancePtr)

	// --- nil pointers - the Go equivalent of a null reference ---
	var np *int
	fmt.Println(np == nil) // true
	// fmt.Println(*np) // <- this PANICS: "nil pointer dereference". Always check for nil first.

	// --- Rule of thumb for when to use pointers ---
	// 1. You need the function to MUTATE the caller's data.
	// 2. The value is large and copying it would be wasteful.
	// 3. You need to represent "no value" distinctly from a valid zero value (nil vs 0).
	// Otherwise, prefer passing by value - it's simpler and avoids aliasing bugs.
}
