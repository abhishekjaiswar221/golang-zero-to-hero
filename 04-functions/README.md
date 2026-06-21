# 04 - Functions

Key Go-specific ideas here:

- **Multiple return values** are the backbone of Go's error-handling style:
  `value, err := doThing()`. No exceptions for expected failure cases.
- **Named returns** pre-declare the return variables and pair well with `defer` (e.g.
  adjusting `err` from a `recover()` right before returning).
- **Variadic params** (`...T`) become a regular slice inside the function; spread an
  existing slice into a call with `slice...`.
- **Closures** capture surrounding variables by reference. Watch for the classic loop-variable
  capture bug (fixed in this folder's example, and fixed by default in Go 1.22+).
- **`defer`** = guaranteed cleanup, LIFO order, args evaluated at defer-time not call-time.
  This is your `try/finally` equivalent.
- **`panic`/`recover`** = Go's *exceptional*-case-only escape hatch. **Not** a substitute for
  normal error returns - idiomatic Go code panics rarely and recovers even more rarely
  (mostly at the edges, e.g. an HTTP server recovering so one bad request doesn't crash
  the whole process).

## Run
```
go run ./04-functions/01-functions-basics/
go run ./04-functions/02-multiple-returns-named/
go run ./04-functions/03-variadic-functions/
go run ./04-functions/04-closures/
go run ./04-functions/05-defer-panic-recover/
```

## Checklist
- [ ] Wrote a function returning `(value, error)` and handled both
- [ ] Wrote a variadic function and called it both normally and with `slice...`
- [ ] Built a closure-based counter
- [ ] Predicted defer execution order before running the example
- [ ] Used `recover()` to stop a panic
