# 10 - Standard Library Tour

Go's standard library is unusually complete for a language this size - you'll rarely need a
third-party package for things other ecosystems consider "core" (HTTP servers, JSON,
crypto, testing are all built in).

- **`strings`/`strconv`**: string manipulation and string<->type conversions. Conversions can
  fail (`strconv.Atoi` returns an error) - Go never silently parses garbage into 0.
  `strings.Builder` avoids O(n²) concatenation in loops.
- **`time`**: durations (`time.Duration`, e.g. `90 * time.Minute`) and Go's famously odd but
  consistent reference-time formatting layout (`"2006-01-02"` instead of `%Y-%m-%d`).
- **`os`/`io`**: file I/O, command-line args (`os.Args`), environment variables. `os.ReadFile`/
  `os.WriteFile` cover small files; `bufio.Scanner` over an `os.Open`'d file streams large ones.
- **`encoding/json`**: struct tags (`` `json:"name"` ``) drive marshal/unmarshal. Only
  exported fields participate. `omitempty` skips zero-valued fields when encoding.

## Run
```
go run ./10-standard-library/01-strings-strconv/
go run ./10-standard-library/02-time/
go run ./10-standard-library/03-os-io-files/
go run ./10-standard-library/04-json/
```

## Checklist
- [ ] Used `strconv.Atoi` and handled its error
- [ ] Formatted a time using Go's reference-time layout
- [ ] Read and wrote a file with `os.ReadFile`/`os.WriteFile`
- [ ] Marshaled a struct to JSON and unmarshaled JSON back into a struct
