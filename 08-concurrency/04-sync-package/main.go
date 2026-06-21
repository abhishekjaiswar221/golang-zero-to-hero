package main

import (
	"fmt"
	"sync"
)

// --- sync.Mutex: protects shared data from concurrent access ---
// Channels are great for PASSING data between goroutines. When multiple
// goroutines need to read/write the SAME shared variable, a mutex is usually
// simpler and more direct.
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock() // defer guarantees the unlock happens even on early return/panic
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func main() {
	counter := SafeCounter{}
	var wg sync.WaitGroup

	// 100 goroutines all incrementing the SAME counter concurrently.
	// Without the mutex, this would have a DATA RACE - run with `go run -race`
	// to see Go's race detector catch it if you remove the locking.
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Increment()
		}()
	}
	wg.Wait()
	fmt.Println("final count:", counter.Value()) // always exactly 100, thanks to the mutex

	// --- sync.Once: run something exactly once, no matter how many goroutines call it ---
	// Common for lazy one-time initialization (e.g. setting up a shared resource).
	var once sync.Once
	setup := func() {
		fmt.Println("expensive setup running...")
	}
	for i := 0; i < 3; i++ {
		once.Do(setup) // only the FIRST call actually runs `setup`
	}

	// --- RWMutex briefly: use when reads vastly outnumber writes ---
	// sync.RWMutex allows many concurrent readers OR one writer (not both at once).
	// Same Lock()/Unlock() API, plus RLock()/RUnlock() for read-only access.
}
