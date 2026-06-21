# 07 - Error Handling

Go has **no exceptions for expected failure** (panic/recover from folder 04 is reserved for
truly exceptional situations). Instead:

- `error` is just an interface: `type error interface { Error() string }`.
- The idiom is `value, err := f(); if err != nil { ... }` - checked explicitly, every call site.
- `errors.New("msg")` for simple errors, `fmt.Errorf("context: %w", err)` to **wrap** an
  underlying error while adding context as it travels up through call layers.
- **Custom error types** (a struct implementing `Error()`) let callers extract structured
  data about the failure, not just a message.
- **Sentinel errors** (package-level `var ErrFoo = errors.New(...)`) let callers check
  "was it specifically this failure" via `errors.Is`.
- `errors.Is(err, ErrFoo)` -> "does this chain contain that exact sentinel?"
  `errors.As(err, &target)` -> "does this chain contain an error of this concrete type? hand
  it to me." Both walk the `%w`-wrapped chain automatically via `Unwrap()`.

## Run
```
go run ./07-error-handling/01-errors-basics/
go run ./07-error-handling/02-custom-errors/
go run ./07-error-handling/03-error-wrapping/
```

## Checklist
- [ ] Comfortable with the `if err != nil` idiom (you'll type this hundreds of times)
- [ ] Built a custom error type and asserted it back out
- [ ] Used `%w` to wrap an error and unwrapped it with `errors.Is`/`errors.As`
- [ ] Can articulate when to panic vs when to return an error (almost always: return an error)
