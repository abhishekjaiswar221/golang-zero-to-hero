package main

import (
	"errors"
	"fmt"
)

// Plain functions to be tested - nothing special here, this is the "production code".
func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

func IsPalindrome(s string) bool {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		if s[i] != s[j] {
			return false
		}
	}
	return true
}

func main() {
	fmt.Println(Add(2, 3))
	// Run the tests for this package with:
	//   go test ./11-testing/
	//   go test -v ./11-testing/   (verbose - shows each test name)
	//   go test -cover ./11-testing/ (shows coverage %)
}
