# 09 - Generics

Added in Go 1.18 - before that, Go genuinely had no generics, which surprises people coming
from other modern languages.

- `[T any]` after a function/type name declares a **type parameter**. `any` means no
  constraint - T can be literally anything.
- `comparable` is a built-in constraint required for `==`/`!=` or map keys.
- You can define **custom constraints** as interfaces listing a union of allowed types
  (`type Number interface { int | int64 | float64 }`).
- Generic **types** (not just functions) exist too - `type Stack[T any] struct { ... }` - and
  methods on them repeat the type parameter: `func (s *Stack[T]) Push(item T)`.
- Type arguments are usually **inferred** from the arguments you pass; explicit
  instantiation (`Sum[int](...)`) is rare and only needed when inference can't figure it out.
- Generics let you avoid both (a) duplicating code per type and (b) using `any` +
  runtime type assertions, which loses compile-time safety and is slower.

## Run
```
go run ./09-generics/01-generic-functions/
go run ./09-generics/02-generic-types/
```

## Checklist
- [ ] Wrote a generic function with an inferred type argument
- [ ] Wrote a custom constraint (union of types)
- [ ] Built a generic type (e.g. a Stack[T]) with methods
