package main

import (
	"errors"
	"fmt"
)

// --- Sentinel errors: predefined error VALUES you can compare against ---
// Exported so callers can check `errors.Is(err, ErrNotFound)`. This is the Go
// equivalent of a custom exception type used for control flow.
var ErrNotFound = errors.New("resource not found")
var ErrUnauthorized = errors.New("unauthorized")

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return "validation failed on " + e.Field
}

func fetchResource(id int) error {
	if id < 0 {
		return &ValidationError{Field: "id"}
	}
	if id == 0 {
		return ErrUnauthorized
	}
	if id > 100 {
		// --- %w wraps an error, preserving the original while adding context ---
		// This is the idiomatic way to add information as an error travels up
		// through call layers, WITHOUT losing the ability to check the root cause.
		return fmt.Errorf("fetchResource(%d): %w", id, ErrNotFound)
	}
	return nil
}

func main() {
	for _, id := range []int{-1, 0, 999, 5} {
		err := fetchResource(id)
		if err == nil {
			fmt.Println(id, "-> ok")
			continue
		}

		fmt.Println(id, "-> error:", err)

		// --- errors.Is: "does this error chain contain THIS specific sentinel?" ---
		// Works even though `err` here is actually a wrapped fmt.Errorf, not
		// ErrNotFound directly - Is() walks the chain via Unwrap().
		if errors.Is(err, ErrNotFound) {
			fmt.Println("  -> handle as 404")
		}
		if errors.Is(err, ErrUnauthorized) {
			fmt.Println("  -> handle as 401")
		}

		// --- errors.As: "does this error chain contain a *ValidationError, and if so, give it to me" ---
		var valErr *ValidationError
		if errors.As(err, &valErr) {
			fmt.Println("  -> bad field:", valErr.Field)
		}
	}

	// Rule of thumb:
	//  - errors.Is  -> "is this THAT specific error (sentinel)?"
	//  - errors.As  -> "is this (or does it wrap) an error of THIS TYPE? give it to me"
	//  - %w in fmt.Errorf -> the glue that keeps the chain walkable by both.
}
