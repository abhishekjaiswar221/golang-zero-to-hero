package main

import (
	"fmt"
	"time"
)

func main() {
	// --- time.Now() and formatting ---
	now := time.Now()
	fmt.Println(now)

	// Go's date formatting is REFERENCE-based, not symbolic like strftime (%Y-%m-%d).
	// You format a SPECIFIC reference instant: Mon Jan 2 15:04:05 MST 2006.
	// Wherever that reference value's pieces appear, your actual time's pieces go.
	fmt.Println(now.Format("2006-01-02"))         // e.g. "2026-06-21"
	fmt.Println(now.Format("2006-01-02 15:04:05")) // date + time
	fmt.Println(now.Format("Jan 2, 2006"))         // "Jun 21, 2026"
	fmt.Println(now.Format(time.RFC3339))          // a common standard format, built in

	// --- Durations ---
	d := 90 * time.Minute
	fmt.Println(d)             // "1h30m0s"
	fmt.Println(d.Hours())     // 1.5

	// --- Arithmetic on time ---
	later := now.Add(2 * time.Hour)
	fmt.Println(later.After(now)) // true

	deadline := now.Add(-24 * time.Hour) // subtract by adding a negative duration
	fmt.Println(deadline.Before(now))     // true

	elapsed := later.Sub(now)
	fmt.Println(elapsed) // "2h0m0s"

	// --- Parsing a time from a string (the reverse of Format) ---
	parsed, err := time.Parse("2006-01-02", "2026-01-15")
	if err != nil {
		fmt.Println("parse error:", err)
	}
	fmt.Println(parsed)

	// --- Sleeping / timers (used heavily in concurrency, folder 08) ---
	start := time.Now()
	time.Sleep(10 * time.Millisecond)
	fmt.Println("slept for:", time.Since(start)) // time.Since(t) == time.Now().Sub(t)
}
