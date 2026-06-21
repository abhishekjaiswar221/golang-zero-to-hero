package main

// A concurrent URL health checker - pulls together: goroutines, channels,
// worker pools, sync.WaitGroup, select with timeout, and net/http. This is
// the kind of small tool real Go services use concurrency for: checking many
// independent things faster than doing them one at a time.
//
// Usage:
//   go run ./13-capstone-projects/02-concurrent-url-checker/

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type CheckResult struct {
	URL        string
	StatusCode int
	Err        error
	Duration   time.Duration
}

func checkURL(url string) CheckResult {
	start := time.Now()

	client := http.Client{Timeout: 5 * time.Second} // built-in per-request timeout
	resp, err := client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{URL: url, Err: err, Duration: duration}
	}
	defer resp.Body.Close() // always close the response body to avoid leaking connections

	return CheckResult{URL: url, StatusCode: resp.StatusCode, Duration: duration}
}

// worker pulls URLs off `urls`, checks each, and sends the CheckResult to `results`.
func worker(id int, urls <-chan string, results chan<- CheckResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for url := range urls {
		results <- checkURL(url)
	}
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://pkg.go.dev",
		"https://golang.org",
		"https://this-domain-should-not-exist-roadmap.invalid",
	}

	const numWorkers = 3

	urlChan := make(chan string, len(urls))
	resultsChan := make(chan CheckResult, len(urls))
	var wg sync.WaitGroup

	// Start a bounded pool of workers - same pattern as folder 08, lesson 05.
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(w, urlChan, resultsChan, &wg)
	}

	// Feed all URLs in.
	for _, u := range urls {
		urlChan <- u
	}
	close(urlChan)

	// Close resultsChan only after every worker has finished sending.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	fmt.Printf("checking %d URLs with %d workers...\n\n", len(urls), numWorkers)

	for r := range resultsChan {
		if r.Err != nil {
			fmt.Printf("FAIL  %-50s  error: %v\n", r.URL, r.Err)
			continue
		}
		fmt.Printf("OK    %-50s  status=%d  took=%v\n", r.URL, r.StatusCode, r.Duration.Round(time.Millisecond))
	}

	// Try bumping numWorkers down to 1 and watch the total time increase -
	// that's the concrete payoff of concurrency made visible.
}
