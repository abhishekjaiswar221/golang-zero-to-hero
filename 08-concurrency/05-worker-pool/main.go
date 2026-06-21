package main

import (
	"fmt"
	"sync"
	"time"
)

// --- Worker pool: the canonical real-world concurrency pattern in Go ---
// A fixed number of worker goroutines pull jobs from a shared channel and send
// results to another channel. This caps concurrency (don't spawn 10,000
// goroutines for 10,000 jobs if you only want, say, 5 running at once - e.g. to
// avoid overwhelming a downstream API or database).

// Directional channel types document intent:
//   jobs <-chan int    -> this function only RECEIVES from jobs
//   results chan<- int -> this function only SENDS to results
func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs { // keeps pulling jobs until `jobs` is closed and drained
		time.Sleep(50 * time.Millisecond) // simulate work (e.g. an API call)
		result := job * job
		fmt.Printf("worker %d: %d^2 = %d\n", id, job, result)
		results <- result
	}
}

func main() {
	const numJobs = 9
	const numWorkers = 3 // only 3 goroutines process all 9 jobs - bounded concurrency

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)
	var wg sync.WaitGroup

	// Start the fixed pool of workers.
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Feed all the jobs in.
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // signals workers: no more jobs coming, exit the `range jobs` loop once drained

	// Close `results` only after ALL workers are done sending to it - otherwise
	// you'd risk closing it while a worker is still mid-send.
	go func() {
		wg.Wait()
		close(results)
	}()

	total := 0
	for r := range results {
		total += r
	}
	fmt.Println("sum of all squares:", total)

	// This pattern (bounded workers + job channel + result channel + WaitGroup)
	// is the backbone of most real Go concurrent pipelines: rate-limited API
	// clients, batch processors, concurrent file processors, etc.
}
