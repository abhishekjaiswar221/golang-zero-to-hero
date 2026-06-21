package main

import (
	"errors"
	"fmt"
)

// --- The `error` interface - it's just this, nothing magic: ---
//   type error interface { Error() string }
// Any type with an Error() string method IS an error. This is the same implicit-
// satisfaction idea from interfaces (folder 06), applied to Go's whole error story.

func divide(a, b float64) (float64, error) {
	if b == 0 {
		// errors.New() is the simplest way to create an error value.
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func parseAge(age int) error {
	if age < 0 {
		// fmt.Errorf is like errors.New but supports Printf-style formatting -
		// the most commonly used error constructor in real code.
		return fmt.Errorf("invalid age: %d (must be >= 0)", age)
	}
	return nil
}

func main() {
	// --- THE idiomatic Go error-handling shape: check immediately, handle, move on ---
	result, err := divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	// Note: there's no try/catch. Errors are values, checked explicitly, every time.
	// This is more verbose than exceptions but makes failure paths impossible to
	// accidentally skip - the compiler doesn't force you to check `err`, but
	// `go vet`/linters and code review culture do.

	if err := parseAge(-5); err != nil {
		fmt.Println("Error:", err)
	}

	// --- nil is the "no error" value - ALWAYS compare against nil, never against "" ---
	if err := parseAge(25); err == nil {
		fmt.Println("age is valid")
	}
}
