# 03 - Data Structures

The single most important mental model from this folder:

- **Arrays are fixed-size value types.** Rarely used directly.
- **Slices are what you actually use.** They're a view (pointer + length + capacity) over a
  backing array. Slicing an existing slice **shares memory** - mutating the sub-slice can
  mutate the original. `append` may or may not reallocate, so always do
  `s = append(s, x)`, never discard the result.
- **Maps** are hash tables with **non-deterministic iteration order** (by design, to stop
  people relying on it). Reading a missing key gives the zero value; use the
  `value, ok := m[key]` idiom to detect "missing" explicitly. Writing to a `nil` map panics.
- **Structs** are Go's classes-without-inheritance. Composition via **embedding** (an
  unnamed field) is the idiomatic alternative to subclassing - fields/methods get "promoted"
  to the outer struct.
- Both **arrays and structs are value types** - assigning or passing them copies all the data.
  Slices and maps behave more like reference types because they internally hold pointers.

## Run
```
go run ./03-data-structures/01-arrays/
go run ./03-data-structures/02-slices/
go run ./03-data-structures/03-maps/
go run ./03-data-structures/04-structs/
```

## Checklist
- [ ] Can explain why slicing shares a backing array
- [ ] Used `make()` with a capacity hint
- [ ] Used the "comma ok" idiom on a map
- [ ] Built a struct with an embedded type and accessed a promoted field
