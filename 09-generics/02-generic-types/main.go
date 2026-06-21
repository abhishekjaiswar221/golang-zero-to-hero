package main

import "fmt"

// --- Generic types: structs (and other types) can take type parameters too ---
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T // the zero value for whatever T turns out to be
	if len(s.items) == 0 {
		return zero, false
	}
	last := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return last, true
}

func (s *Stack[T]) Len() int {
	return len(s.items)
}

// A generic Pair type - similar to tuples in languages that have them natively.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func main() {
	// Stack[int] and Stack[string] are distinct instantiations of the same generic type.
	intStack := &Stack[int]{}
	intStack.Push(1)
	intStack.Push(2)
	intStack.Push(3)

	for intStack.Len() > 0 {
		v, _ := intStack.Pop()
		fmt.Println(v) // 3, 2, 1 - LIFO
	}

	stringStack := &Stack[string]{}
	stringStack.Push("a")
	stringStack.Push("b")
	v, ok := stringStack.Pop()
	fmt.Println(v, ok) // "b" true

	p := Pair[string, int]{Key: "age", Value: 30}
	fmt.Println(p.Key, p.Value)

	// Real-world use case: this Stack[T] replaces what used to require either a
	// Stack per type (IntStack, StringStack, ...) or a StackOfAny using `any`
	// with manual type assertions on every Pop().
}
