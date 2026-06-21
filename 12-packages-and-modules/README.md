# 12 - Packages & Modules

- **Package** = one directory of `.go` files sharing the same `package <name>` declaration.
  By convention, the package name matches the folder name (lowercase, no underscores).
- **Module** = one or more packages versioned/distributed together, declared by a `go.mod`
  file. This whole roadmap repo is a single module (`golang-roadmap`, see the root `go.mod`)
  containing many packages (one per lesson folder).
- **Import paths** are `<module path>/<sub-folder path>` - see `main.go` in this folder
  importing `golang-roadmap/12-packages-and-modules/mathutils`.
- **Exported vs unexported**: capitalized identifiers (`Square`) are visible to importers;
  lowercase ones (`helper`) are private to the package. This is Go's ENTIRE visibility
  system - no `public`/`private`/`protected` keywords.
- `go mod tidy` keeps `go.mod` (and `go.sum`, once you have external dependencies) in sync
  with your imports.
- For a real multi-module setup (rare, mostly for very large codebases or independently
  versioned libraries), each module gets its own `go.mod`, and `go.work` files coordinate
  multiple modules during local development.

## Run
```
go run ./12-packages-and-modules/
```

## Checklist
- [ ] Wrote a package with both an exported and unexported function
- [ ] Imported and used it from another package using the full module-relative path
- [ ] Tried calling the unexported function from outside its package and saw the compile error
