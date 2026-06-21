# 05 - Pointers

The core fact that explains 90% of "why doesn't my function update the value": **Go passes
everything by value, including structs.** A function parameter of type `Account` gets its own
copy; a parameter of type `*Account` gets the original's address and can mutate it.

- `&x` -> get the address of `x` (produces a `*T`)
- `*p` -> dereference `p` (get/set the value `p` points to)
- Go auto-dereferences struct field access through a pointer: `a.Balance` works even if `a`
  is `*Account` - no need for `(*a).Balance`.
- Slices and maps already contain an internal pointer, which is why mutating their contents
  through a function works WITHOUT passing `*[]int` or `*map[string]int` - but resizing
  (e.g. `append` past capacity inside a function) won't be visible to the caller unless you
  return the new slice or pass a pointer to the slice itself.
- `nil` pointer dereference is Go's "null reference exception" - always nil-check before `*p`.

## Run
```
go run ./05-pointers/01-pointers-basics/
```

## Checklist
- [ ] Can explain why `depositWrong` doesn't work but `depositCorrect` does
- [ ] Comfortable with `&` and `*`
- [ ] Know when to choose a pointer receiver/param vs a value one (rule of thumb above)
