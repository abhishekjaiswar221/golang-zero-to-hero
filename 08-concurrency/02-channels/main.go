package main

import "fmt"

// --- Channels: typed pipes for goroutines to communicate safely ---
// Go's mantra: "Don't communicate by sharing memory; share memory by communicating."
// Channels are how you pass data BETWEEN goroutines instead of both touching the
// same variable directly.

func main() {
	// --- Unbuffered channel: send BLOCKS until someone receives, and vice versa ---
	// This makes unbuffered channels a synchronization point, not just a queue.
	ch := make(chan string)

	go func() {
		ch <- "hello from goroutine" // blocks here until main receives
	}()

	msg := <-ch // blocks here until the goroutine sends
	fmt.Println(msg)

	// --- Buffered channel: send only blocks once the buffer is FULL ---
	buffered := make(chan int, 3)
	buffered <- 1
	buffered <- 2
	buffered <- 3
	// buffered <- 4 // this would block - the buffer (capacity 3) is full
	fmt.Println(<-buffered, <-buffered, <-buffered)

	// --- close(): signals "no more values are coming" ---
	// Only the SENDER should close a channel. Receiving from a closed channel
	// after it's drained gives the zero value immediately (never blocks).
	results := make(chan int)
	go func() {
		for i := 1; i <= 5; i++ {
			results <- i * i
		}
		close(results) // tell receivers we're done
	}()

	// --- range over a channel: reads until the channel is closed, then stops automatically ---
	for v := range results {
		fmt.Println("squared:", v)
	}

	// --- "comma ok" on a channel receive: detect closed vs. a real zero value ---
	v, ok := <-results
	fmt.Println(v, ok) // 0 false - channel is closed and drained

	// Directional channel types (chan<- T = send-only, <-chan T = receive-only) are
	// commonly used in function signatures to document/enforce intent - see the
	// worker pool lesson for this in practice.
}
