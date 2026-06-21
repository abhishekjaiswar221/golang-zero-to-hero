package main

import (
	"fmt"
	"sync"
	"time"
)

// --- Goroutines: lightweight threads managed by the Go runtime, not the OS ---
// You can spawn thousands of them cheaply (a few KB of stack each, growable).
// Starting one is as simple as putting `go` before a function call.

func sayHello(name string) {
	fmt.Println("Hello from", name)
}

func main() {
	// --- The #1 beginner mistake: main() doesn't wait for goroutines ---
	go sayHello("goroutine A") // fires off and returns IMMEDIATELY - doesn't block
	go sayHello("goroutine B")
	fmt.Println("main continues immediately...")
	// Without something to wait on, main() might exit before the goroutines even run.
	// time.Sleep is a HACK to "fix" this for demo purposes only - never use it for
	// real synchronization in production code.
	time.Sleep(50 * time.Millisecond)

	fmt.Println("---")

	// --- The correct way to wait: sync.WaitGroup ---
	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1) // increment the counter BEFORE starting the goroutine
		go func(n int) {
			defer wg.Done() // decrement when this goroutine finishes
			fmt.Println("worker", n, "doing work")
		}(i) // pass `i` as an argument - avoids the loop-variable-capture gotcha from folder 04
	}

	wg.Wait() // blocks until the counter returns to zero
	fmt.Println("all workers done")

	// Goroutines share memory with the rest of the program (unlike OS processes),
	// which is powerful but means you need to coordinate access to shared data -
	// that's exactly what channels (next lesson) and sync primitives are for.
}
