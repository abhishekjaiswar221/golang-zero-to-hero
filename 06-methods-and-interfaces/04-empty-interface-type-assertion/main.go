package main

import "fmt"

// --- Type assertions: extracting the concrete type back out of an interface value ---
func describe(i interface{}) {
	// "comma ok" form - SAFE, never panics, `ok` tells you if the assertion worked.
	if s, ok := i.(string); ok {
		fmt.Println("it's a string of length", len(s))
		return
	}
	if n, ok := i.(int); ok {
		fmt.Println("it's an int, doubled:", n*2)
		return
	}
	fmt.Println("unknown type")
}

// Stringer is the single most common small interface in Go - implementing it lets
// fmt.Println / fmt.Printf("%v") automatically use your custom string representation.
type Stringer interface {
	String() string
}

type Money int // cents

func (m Money) String() string {
	return fmt.Sprintf("$%.2f", float64(m)/100)
}

func main() {
	describe("hello")
	describe(42)
	describe(3.14) // falls through to "unknown type" - no float64 case handled here

	// --- The PANICKING form of type assertion (no "ok") - use only when you're SURE ---
	var i interface{} = "certain string"
	s := i.(string) // if i were NOT a string, this panics: "interface conversion"
	fmt.Println(s)

	price := Money(1050)
	fmt.Println(price) // automatically calls String() -> "$10.50", not the raw int 1050

	// --- Type switch recap (also seen in folder 02) - the idiomatic way to handle
	// "many possible types" instead of a chain of if/type-assertion ---
	values := []interface{}{42, "hi", 3.14, true}
	for _, v := range values {
		switch x := v.(type) {
		case int:
			fmt.Println("int:", x)
		case string:
			fmt.Println("string:", x)
		default:
			fmt.Printf("other (%T): %v\n", x, x)
		}
	}
}
