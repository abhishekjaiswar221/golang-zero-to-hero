package main

import "fmt"

// --- Structs: Go's substitute for classes ---
// No inheritance - Go favors composition (embedding, shown below) over classical OOP.
type Person struct {
	Name string // Capitalized field = exported (public, visible outside this package)
	Age  int
	city string // lowercase field = unexported (private to this package)
}

// Struct embedding - "is-a"/"has-a" via composition instead of `extends`.
// Employee gets all of Person's fields/methods "promoted" to it automatically.
type Employee struct {
	Person   // embedded struct (no field name = embedding, not a regular field)
	Salary float64
}

func main() {
	// --- Creating structs ---
	p1 := Person{Name: "Asha", Age: 28, city: "Pune"} // field names explicit - preferred, order-independent
	p2 := Person{"Ravi", 35, "Mumbai"}                 // positional - works but fragile, avoid in real code
	fmt.Println(p1, p2)

	// Zero-value struct - all fields get their own zero values
	var p3 Person
	fmt.Println(p3) // { 0 } -> empty string, 0, empty string

	// --- Accessing / modifying fields ---
	p1.Age = 29
	fmt.Println(p1.Name, p1.Age)

	// --- Structs are VALUE types too (just like arrays) ---
	p4 := p1
	p4.Name = "Changed"
	fmt.Println(p1.Name, p4.Name) // p1 unaffected - full copy happened

	// --- Embedding in action ---
	e := Employee{
		Person: Person{Name: "Kiran", Age: 40, city: "Bengaluru"},
		Salary: 90000,
	}
	fmt.Println(e.Name, e.Age, e.Salary) // e.Name works directly - "promoted" from Person

	// --- Anonymous structs - handy for throwaway, one-off data shapes ---
	point := struct {
		X, Y int
	}{X: 3, Y: 4}
	fmt.Println(point)

	// --- Struct comparison ---
	// Structs are comparable with == IF all their fields are comparable.
	a := Person{Name: "A", Age: 1, city: "X"}
	b := Person{Name: "A", Age: 1, city: "X"}
	fmt.Println(a == b) // true - field-by-field comparison

	// --- Tags: metadata used by reflection-based libraries (json, validation, etc.) ---
	// Covered properly in folder 10 (encoding/json) - just know they exist on struct fields:
	type Config struct {
		Port int `json:"port"`
	}
	_ = Config{}
}
