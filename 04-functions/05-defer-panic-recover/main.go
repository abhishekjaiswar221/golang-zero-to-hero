package main

import "fmt"

// --- defer: schedules a call to run when the SURROUNDING FUNCTION returns ---
// This is Go's substitute for try/finally - used constantly for cleanup
// (closing files, unlocking mutexes, closing DB connections, etc).
func readFile() {
	fmt.Println("opening file")
	defer fmt.Println("closing file") // runs LAST, no matter how the function exits
	fmt.Println("reading file")
	// "closing file" prints after "reading file", even though defer appears earlier in the code.
}

// Multiple defers run in LIFO order (last deferred, first executed) - like a stack.
func multipleDefers() {
	defer fmt.Println("1st deferred (runs LAST)")
	defer fmt.Println("2nd deferred (runs middle)")
	defer fmt.Println("3rd deferred (runs FIRST)")
	fmt.Println("function body")
}

// Deferred function arguments are evaluated IMMEDIATELY, when the defer statement runs -
// only the CALL itself is delayed.
func deferArgEvaluation() {
	x := 1
	defer fmt.Println("deferred x was:", x) // captures x=1 right now
	x = 2
	fmt.Println("current x:", x)
}

// --- panic: Go's mechanism for unrecoverable errors (use SPARINGLY) ---
// Unlike exceptions in other languages, panic is NOT meant for normal control flow.
// Normal, expected failures should return an `error` (see folder 07). Panic is for
// truly exceptional situations (programmer bugs, corrupted invariants).
func mayPanic(x int) {
	if x < 0 {
		panic("x cannot be negative") // unwinds the stack, running deferred calls along the way
	}
	fmt.Println("x is fine:", x)
}

// --- recover: stops a panic mid-unwind, only works inside a deferred function ---
func safeCall(x int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered from panic:", r)
		}
	}()
	mayPanic(x)
	fmt.Println("this line only runs if mayPanic did NOT panic")
}

func main() {
	readFile()
	fmt.Println("---")
	multipleDefers()
	fmt.Println("---")
	deferArgEvaluation()
	fmt.Println("---")
	safeCall(5)   // no panic - prints "x is fine: 5" then the next line
	safeCall(-1)  // panics, recovered, program keeps running
	fmt.Println("program continues normally after a recovered panic")
}
