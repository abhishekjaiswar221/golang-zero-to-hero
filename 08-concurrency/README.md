# 08 - Concurrency

This is Go's headline feature. Spend real time here.

- **Goroutines** (`go f()`) are cheap, runtime-managed lightweight threads. `main()` does
  **not** wait for them automatically - you need `sync.WaitGroup` (or a channel) to wait
  properly. Never use `time.Sleep` for real synchronization - it's a demo-only hack.
- **Channels** are typed pipes between goroutines - "share memory by communicating," not
  the other way around. Unbuffered channels synchronize sender and receiver; buffered
  channels only block once full. Only the sender should `close()` a channel; receiving from
  a closed, drained channel returns the zero value immediately.
- **`select`** waits on multiple channel operations at once - essential for timeouts
  (`time.After`), non-blocking checks (`default` case), and merging multiple data sources.
- **`sync.Mutex`** protects shared state that's accessed directly by multiple goroutines
  (rather than passed via a channel). `sync.WaitGroup` waits for a group of goroutines to
  finish. `sync.Once` runs init code exactly once.
- **Worker pools** (lesson 05) are the pattern you'll reach for constantly: bounded
  concurrency over a job channel, results collected on another channel, `WaitGroup` to
  know when to close `results`.
- **Run with the race detector** while learning: `go run -race ./08-concurrency/04-sync-package/`
  — remove the mutex locking temporarily and watch it catch the data race. This builds real
  intuition fast.

## Run
```
go run ./08-concurrency/01-goroutines/
go run ./08-concurrency/02-channels/
go run ./08-concurrency/03-select/
go run ./08-concurrency/04-sync-package/
go run ./08-concurrency/05-worker-pool/
```

## Checklist
- [ ] Explain why `go run` without a `WaitGroup`/channel might print nothing
- [ ] Built an unbuffered AND a buffered channel example
- [ ] Used `select` with a timeout
- [ ] Used `sync.Mutex` to protect a shared counter, verified with `-race`
- [ ] Built (or re-typed from memory) the worker pool pattern
