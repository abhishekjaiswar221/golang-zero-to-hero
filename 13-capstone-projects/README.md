# 13 - Capstone Projects

Two small, complete programs that combine everything from folders 00-12. The goal here is
synthesis - you've learned the pieces individually, these put them together.

## 1. CLI To-Do App (`01-cli-todo-app`)

Combines: structs, slices, JSON marshal/unmarshal, file I/O (`os.ReadFile`/`WriteFile`),
error wrapping, `os.Args` parsing, and a switch-based command dispatcher.

```
go run ./13-capstone-projects/01-cli-todo-app/ add "Learn Go generics"
go run ./13-capstone-projects/01-cli-todo-app/ add "Build something real"
go run ./13-capstone-projects/01-cli-todo-app/ list
go run ./13-capstone-projects/01-cli-todo-app/ done 1
go run ./13-capstone-projects/01-cli-todo-app/ list
go run ./13-capstone-projects/01-cli-todo-app/ remove 2
```

State persists to `todos.json` next to wherever you run it from.

**Extend it yourself** (good practice exercises):
- Add a `priority` field and sort `list` output by it.
- Add due dates using the `time` package.
- Write table-driven tests (folder 11 style) for `nextID` and the add/done/remove logic.

## 2. Concurrent URL Checker (`02-concurrent-url-checker`)

Combines: goroutines, channels, a bounded worker pool, `sync.WaitGroup`, and `net/http`.
Checks multiple URLs concurrently instead of one-by-one, and reports status/latency/errors
for each.

```
go run ./13-capstone-projects/02-concurrent-url-checker/
```

**Extend it yourself**:
- Add a `select`-based per-request timeout instead of relying only on `http.Client.Timeout`.
- Read the URL list from a file or `os.Args` instead of a hardcoded slice.
- Add a retry (e.g. 1 retry on failure) using a small loop around `checkURL`.
- Turn `numWorkers` into a flag (see the `flag` package - not covered elsewhere in this
  roadmap, a good next thing to look up on your own).

## Checklist
- [ ] Ran the to-do app through add/list/done/remove and inspected `todos.json`
- [ ] Ran the URL checker and identified which result hit the deliberately-broken URL
- [ ] Implemented at least one "extend it yourself" idea from either project

## What's next, beyond this roadmap

You now have a solid 0-to-hero foundation. Natural next steps depend on what you want to
build:
- **Web services**: `net/http`, then a router like `chi` or `gin`, then a database driver
  (`database/sql` + `pgx`/`sqlite3`).
- **CLIs**: the `flag` package, then `cobra` for larger CLIs.
- **Concurrency depth**: `context` package (cancellation/deadlines across goroutines) -
  a natural follow-up to folder 08.
- Read real code: the Go standard library itself is excellent, idiomatic Go to study.
