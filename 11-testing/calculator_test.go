package main

import "testing"

// --- Go's testing convention, all enforced by the tool, not just style: ---
// - file must end in _test.go
// - function must start with Test, take *testing.T, return nothing
// No separate test framework/library needed - "testing" is part of the standard library.

func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		// t.Errorf marks the test FAILED but keeps running the rest of the function.
		// t.Fatalf would stop this test function immediately - use it when continuing
		// after a failure doesn't make sense (e.g. a setup step failed).
		t.Errorf("Add(2, 3) = %d; want 5", result)
	}
}

// --- Table-driven tests: THE idiomatic Go testing pattern ---
// Instead of one Test function per case, define a slice of cases and loop over them.
// This scales to dozens of cases without dozens of near-duplicate functions.
func TestAddTableDriven(t *testing.T) {
	cases := []struct {
		name string
		a, b int
		want int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -1, -1, -2},
		{"zero", 0, 5, 5},
	}

	for _, tc := range cases {
		// t.Run creates a named SUBTEST - failures report exactly which case failed,
		// and you can run a single subtest with `go test -run TestAddTableDriven/zero`.
		t.Run(tc.name, func(t *testing.T) {
			got := Add(tc.a, tc.b)
			if got != tc.want {
				t.Errorf("Add(%d, %d) = %d; want %d", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	result, err := Divide(10, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err) // setup/precondition failed - stop this test now
	}
	if result != 5 {
		t.Errorf("got %v; want 5", result)
	}
}

func TestDivideByZero(t *testing.T) {
	// Testing the ERROR path is just as important as testing the happy path.
	_, err := Divide(10, 0)
	if err == nil {
		t.Error("expected an error when dividing by zero, got nil")
	}
}

func TestIsPalindrome(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"racecar", true},
		{"hello", false},
		{"", true}, // edge case: empty string - ALWAYS think about edge cases in tests
		{"a", true},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got := IsPalindrome(tc.input)
			if got != tc.want {
				t.Errorf("IsPalindrome(%q) = %v; want %v", tc.input, got, tc.want)
			}
		})
	}
}
