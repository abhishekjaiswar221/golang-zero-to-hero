package main

import "fmt"

// --- Custom error types: any struct with an Error() string method ---
// Useful when callers need to programmatically inspect WHY something failed,
// not just read a message.
type ValidationError struct {
	Field string
	Msg   string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Msg)
}

type NotFoundError struct {
	Resource string
	ID       int
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with id %d not found", e.Resource, e.ID)
}

func validateUsername(name string) error {
	if len(name) < 3 {
		return &ValidationError{Field: "username", Msg: "must be at least 3 characters"}
	}
	return nil
}

func findUser(id int) error {
	if id != 1 {
		return &NotFoundError{Resource: "user", ID: id}
	}
	return nil
}

func main() {
	err := validateUsername("ab")
	if err != nil {
		fmt.Println(err)

		// --- errors.As: check if an error IS (or wraps) a specific custom type ---
		// This is how you recover the structured fields, not just the message string.
		var valErr *ValidationError
		if asValidationError(err, &valErr) {
			fmt.Println("failed field was:", valErr.Field)
		}
	}

	err = findUser(42)
	if err != nil {
		fmt.Println(err)
	}
}

// Tiny local helper mirroring errors.As for clarity - the real errors.As (used in
// the next lesson) does this generically for any error type, including wrapped ones.
func asValidationError(err error, target **ValidationError) bool {
	if v, ok := err.(*ValidationError); ok {
		*target = v
		return true
	}
	return false
}
