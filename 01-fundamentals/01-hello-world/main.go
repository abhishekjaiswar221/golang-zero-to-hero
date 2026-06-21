// Every executable Go program starts here: package main + func main().
package main

// "fmt" is Go's formatted I/O package (like printf in C, or `fmt` module elsewhere).
// Go has NO wildcard imports and NO unused-import tolerance: importing something
// you don't use is a compile error, not a warning. This keeps imports honest.
import "fmt"

func main() {
	fmt.Println("Hello, Go!")

	// Run this file with:
	//   go run ./01-fundamentals/01-hello-world/
	// Go compiles to a native binary - there's no separate "interpreter step",
	// `go run` just compiles to a temp binary and executes it immediately.
}
