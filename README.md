# Go: Zero to Hero Roadmap

You already know how to program — this roadmap skips "what is a variable" and focuses on
**what's different/idiomatic in Go**. Each folder is a self-contained topic. Inside each
topic folder, every lesson lives in its own sub-folder with a runnable `main.go`.

## How to use this

1. Install Go (see `00-setup/README.md`).
2. Work through folders **in numeric order** — each builds on the last.
3. In every lesson folder, run the file:
   ```
   go run ./01-fundamentals/01-hello-world/
   ```
4. Read the comments in the code — that's where the actual teaching happens, not in the READMEs.
5. Each topic folder has its own `README.md` with a short concept summary + checklist.

## Roadmap

| # | Folder | Topic | You'll learn |
|---|--------|-------|---------------|
| 00 | `00-setup` | Installing Go & tooling | go.mod, `go run`/`build`/`fmt`/`vet`, workspace layout |
| 01 | `01-fundamentals` | Syntax basics | variables, zero values, types, constants, `iota`, operators |
| 02 | `02-control-flow` | Control flow | `if`, `switch` (no fallthrough by default!), `for` (Go's only loop) |
| 03 | `03-data-structures` | Core data types | arrays vs slices, maps, structs |
| 04 | `04-functions` | Functions | multiple returns, named returns, variadics, closures, `defer`/`panic`/`recover` |
| 05 | `05-pointers` | Pointers | `&`/`*`, pass-by-value semantics, when pointers matter |
| 06 | `06-methods-and-interfaces` | OOP the Go way | methods, interfaces (implicit satisfaction), embedding, type assertions |
| 07 | `07-error-handling` | Errors, not exceptions | the `error` interface, custom errors, wrapping (`%w`, `errors.Is/As`) |
| 08 | `08-concurrency` | Goroutines & channels | goroutines, channels, `select`, `sync` package, worker pools |
| 09 | `09-generics` | Generics (Go 1.18+) | type parameters, constraints |
| 10 | `10-standard-library` | Stdlib tour | `strings`/`strconv`, `time`, `os`/`io`, `encoding/json` |
| 11 | `11-testing` | Testing | `go test`, table-driven tests, `testing.T` |
| 12 | `12-packages-and-modules` | Project structure | writing/importing your own packages, modules |
| 13 | `13-capstone-projects` | Build something real | CLI to-do app, concurrent URL checker |

## Suggested pace

- **Week 1**: 00–03 (syntax fluency)
- **Week 2**: 04–06 (functions, pointers, interfaces — this is where Go starts feeling different)
- **Week 3**: 07–09 (errors, concurrency, generics — Go's signature features)
- **Week 4**: 10–13 (stdlib, testing, real project structure, capstones)

Concurrency (08) is Go's headline feature — don't rush it.

## Checklist

- [ ] 00 - Setup
- [ ] 01 - Fundamentals
- [ ] 02 - Control flow
- [ ] 03 - Data structures
- [ ] 04 - Functions
- [ ] 05 - Pointers
- [ ] 06 - Methods & interfaces
- [ ] 07 - Error handling
- [ ] 08 - Concurrency
- [ ] 09 - Generics
- [ ] 10 - Standard library
- [ ] 11 - Testing
- [ ] 12 - Packages & modules
- [ ] 13 - Capstone projects
