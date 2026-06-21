package main

import "fmt"

// --- Struct embedding revisited: composition over inheritance ---
type Engine struct {
	HorsePower int
}

func (e Engine) Start() string {
	return "Engine starting..."
}

type Car struct {
	Engine // embedded - Car "has-a" Engine, but Start() gets promoted as if Car "is-a" Engine
	Brand  string
}

// Car can OVERRIDE a promoted method just by defining its own with the same name.
type SportsCar struct {
	Engine
	Brand string
}

func (s SportsCar) Start() string {
	return s.Brand + " roars to life! (" + s.Engine.Start() + ")"
}

// --- Interface embedding: composing bigger interfaces from smaller ones ---
// This is exactly how io.ReadWriter is built from io.Reader + io.Writer in the stdlib.
type Reader interface {
	Read() string
}

type Writer interface {
	Write(data string)
}

type ReadWriter interface {
	Reader
	Writer
}

type File struct {
	content string
}

func (f *File) Read() string       { return f.content }
func (f *File) Write(data string) { f.content = data }

func main() {
	car := Car{Engine: Engine{HorsePower: 150}, Brand: "Toyota"}
	fmt.Println(car.Start())      // promoted method - reads naturally
	fmt.Println(car.HorsePower)   // promoted field

	sports := SportsCar{Engine: Engine{HorsePower: 500}, Brand: "Ferrari"}
	fmt.Println(sports.Start()) // uses SportsCar's own Start, which calls the embedded one explicitly

	var rw ReadWriter = &File{}
	rw.Write("hello")
	fmt.Println(rw.Read())

	// Takeaway: Go gives you code reuse (embedding) and polymorphism (interfaces)
	// WITHOUT a class hierarchy. There's no `super`, no `extends` - just composition.
}
