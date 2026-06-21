# 01 - Fundamentals

The Go-specific things to internalize here (skip past anything that's "just like every
other language"):

- **Zero values, not null.** Every type has a usable default. There's no "undefined behavior"
  from uninitialized variables.
- **`:=` vs `var`.** `:=` infers type and only works inside function bodies. Package-level
  declarations need `var`/`const`.
- **Explicit conversions only.** `int` -> `float64` never happens automatically, even in
  arithmetic. This catches a whole class of bugs other languages let slide.
- **No native enums** - the idiomatic substitute is a `type X int` + `const` block using `iota`.
- **No ternary operator.** Use `if`/`else`. It's a deliberate simplicity choice by the language
  designers.
- **`rune` vs `byte` vs character.** Strings are UTF-8 bytes; `len()` counts bytes, not
  characters. This bites people the first time they touch non-ASCII text.

## Run

```
go run ./01-fundamentals/01-hello-world/
go run ./01-fundamentals/02-variables-and-types/
go run ./01-fundamentals/03-constants-and-iota/
go run ./01-fundamentals/04-operators/
```

## Checklist
- [ ] Comfortable with `:=` vs `var`
- [ ] Understand zero values for int/float/string/bool
- [ ] Can write an `iota`-based enum
- [ ] Know why `int(myFloat)` truncates instead of rounding
