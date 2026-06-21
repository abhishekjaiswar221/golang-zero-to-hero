# 06 - Methods & Interfaces

This is where Go starts feeling meaningfully different from class-based OOP languages.

- **Methods** are just functions with a receiver (`func (r Rectangle) Area() ...`). Value
  receiver = operates on a copy; pointer receiver = can mutate the original. If one method
  on a type needs a pointer receiver, make them all pointer receivers for consistency.
- **Interfaces are satisfied implicitly.** There's no `implements` keyword - if a type has the
  right method set, it satisfies the interface, full stop. This enables structural typing and
  means you can define an interface for code you don't own.
- **Small interfaces are idiomatic.** The standard library favors 1-2 method interfaces
  (`io.Reader`, `io.Writer`, `fmt.Stringer`) that get composed together, rather than big
  do-everything interfaces.
- **Embedding** (structs and interfaces) is Go's composition-based alternative to inheritance.
  Promoted fields/methods make the outer type "look like" it has the embedded type's API,
  without an `extends` relationship.
- **`any`** (alias for `interface{}`) accepts anything - use it sparingly, it gives up
  compile-time type checking. Prefer generics (folder 09) when you can.
- **Type assertions / type switches** are how you go from an interface value back to a
  concrete type when you need to.

## Run
```
go run ./06-methods-and-interfaces/01-methods/
go run ./06-methods-and-interfaces/02-interfaces/
go run ./06-methods-and-interfaces/03-embedding/
go run ./06-methods-and-interfaces/04-empty-interface-type-assertion/
```

## Checklist
- [ ] Wrote a method with a pointer receiver that mutates its receiver
- [ ] Defined an interface and had two different structs satisfy it implicitly
- [ ] Used struct embedding to promote a field/method
- [ ] Implemented `String() string` (the `Stringer` interface) on a custom type
- [ ] Used both the safe (`, ok`) and panicking form of a type assertion
