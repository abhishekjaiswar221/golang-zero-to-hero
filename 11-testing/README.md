# 11 - Testing

Testing is built into the language tooling - no third-party framework required to get
started (though `testify` is a popular assertion-helper library in real projects).

- File naming: `xxx_test.go`. Function naming: `func TestXxx(t *testing.T)`.
- `t.Errorf` fails the test but keeps running; `t.Fatalf` stops the current test function
  immediately - use it for failed preconditions/setup, not regular assertions.
- **Table-driven tests** are the dominant Go testing style: a slice of `{input, want}` cases
  looped over with `t.Run(name, func(t *testing.T) {...})` for named, individually-runnable
  subtests.
- Test the error path explicitly, not just the happy path.
- Useful flags: `-v` (verbose), `-cover` (coverage %), `-run <pattern>` (run matching tests
  only).

## Run
```
go test ./11-testing/
go test -v ./11-testing/
go test -cover ./11-testing/
go test -run TestAddTableDriven/zero ./11-testing/
```

## Checklist
- [ ] Wrote a basic `TestXxx` function
- [ ] Converted it to a table-driven test with `t.Run` subtests
- [ ] Tested both the success and the error path of a function
- [ ] Checked coverage with `-cover`
