# 02 - Control Flow

Key differences from most languages:

- **`switch` doesn't fall through by default** - the opposite of C/Java/JS. Use `fallthrough`
  to opt in.
- **Tagless `switch`** (`switch { case cond1: ... }`) is the idiomatic replacement for long
  `if/else if` chains.
- **Type switch** (`switch v := x.(type)`) is how you branch on an interface's concrete type -
  you'll use this constantly once you hit interfaces in folder 06.
- **One loop keyword: `for`.** It does the job of `while`, `do-while`, and `foreach`
  (via `range`) depending on what you put in the header.
- **`range` over a string gives runes, not bytes** - indices can jump by more than 1 for
  multi-byte UTF-8 characters.
- **Labeled break/continue** let you control outer loops from inside nested ones - no `goto`
  hacks needed.

## Run
```
go run ./02-control-flow/01-if-else/
go run ./02-control-flow/02-switch/
go run ./02-control-flow/03-for-loops/
```

## Checklist
- [ ] Used the "if with init statement" pattern
- [ ] Wrote a tagless switch
- [ ] Wrote a type switch
- [ ] Used `range`, and labeled break/continue in a nested loop
