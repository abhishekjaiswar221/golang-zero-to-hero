package main

import (
	"fmt"
	"time"
)

// --- select: like a switch, but for channel operations ---
// It blocks until ONE of its cases can proceed, then runs that case. If multiple
// are ready simultaneously, one is chosen at random (deliberately, to avoid bias).
func main() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "result from ch1"
	}()
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "result from ch2"
	}()

	// Waits for whichever channel becomes ready FIRST.
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}

	// --- select with a timeout - extremely common pattern in real services ---
	slow := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slow <- "finally done"
	}()

	select {
	case res := <-slow:
		fmt.Println(res)
	case <-time.After(100 * time.Millisecond): // fires if `slow` isn't ready in time
		fmt.Println("timed out waiting for slow operation")
	}

	// --- select with default: non-blocking channel check ---
	ready := make(chan int)
	select {
	case v := <-ready:
		fmt.Println("got", v)
	default:
		fmt.Println("nothing ready right now, moving on") // runs immediately, no blocking
	}
}
