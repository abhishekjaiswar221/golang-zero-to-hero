# 00 - Setup

## 1. Install Go

Download from https://go.dev/dl/ and install (Windows: the `.msi` installer handles PATH for you).

Verify:
```
go version
```

## 2. Key concepts before you write code

- **GOROOT**: where Go itself is installed (you rarely touch this).
- **GOPATH**: legacy workspace location (`go env GOPATH`). Modules made this mostly irrelevant.
- **Go Modules**: Go's dependency/versioning system (like `package.json` + npm, or `go.mod` is similar
  to `pom.xml`/`Cargo.toml`). A `go.mod` file at the root of a project marks it as a module.
  This repo already has one at the top level — every folder below is part of the same module,
  so you can `go run ./01-fundamentals/01-hello-world/` from the repo root.

## 3. The tools you'll use constantly

| Command | What it does |
|---|---|
| `go run <path>` | Compile + execute, no leftover binary. Use this for every lesson here. |
| `go build <path>` | Compile to a binary. |
| `go fmt ./...` | Auto-formats code. Go has ONE canonical style — there's no debate, the tool decides. |
| `go vet ./...` | Static analysis — catches common mistakes (e.g. wrong `Printf` verbs). |
| `go test ./...` | Runs tests (see folder 11). |
| `go mod tidy` | Cleans up/adds dependencies in `go.mod`. |
| `go doc <pkg>` | Shows documentation for a package/symbol without leaving the terminal. |

## 4. Editor

VS Code + the official "Go" extension (by the Go team) gives you gofmt-on-save, inline errors,
and `go vet` for free. Since you're already in VS Code via this CLI, just install that extension.

## 5. Project layout convention

Unlike many languages, Go is opinionated about layout:
- One directory = one package.
- A directory named `main` package with a `main()` function = an executable.
- Folder names are lowercase, no underscores (`mathutils`, not `math_utils`).

You'll see this convention used throughout this roadmap (folder `12-packages-and-modules`
covers it explicitly).

- [ ] Go installed, `go version` works
- [ ] VS Code Go extension installed
- [ ] Ran `go run ./01-fundamentals/01-hello-world/` successfully (after folder 01 exists)
