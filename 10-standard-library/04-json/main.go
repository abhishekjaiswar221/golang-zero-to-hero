package main

import (
	"encoding/json"
	"fmt"
)

// --- Struct tags drive how encoding/json maps fields to JSON keys ---
// This is reflection-based - the json package reads these tags at runtime.
type Person struct {
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Email   string `json:"email,omitempty"` // omitempty: skip this field if it's the zero value
	private string `json:"-"`               // unexported fields are NEVER marshaled anyway;
	// "-" is for explicitly excluding an EXPORTED field instead.
}

func main() {
	p := Person{Name: "Asha", Age: 28} // Email left empty on purpose

	// --- Marshal: Go struct -> JSON bytes ---
	jsonData, err := json.Marshal(p)
	if err != nil {
		fmt.Println("marshal error:", err)
		return
	}
	fmt.Println(string(jsonData)) // {"name":"Asha","age":28}  -- note: no "email" key, thanks to omitempty

	// MarshalIndent for human-readable, pretty-printed output
	prettyJSON, _ := json.MarshalIndent(p, "", "  ")
	fmt.Println(string(prettyJSON))

	// --- Unmarshal: JSON bytes -> Go struct ---
	jsonInput := `{"name":"Ravi","age":35,"email":"ravi@example.com"}`
	var decoded Person
	err = json.Unmarshal([]byte(jsonInput), &decoded) // note the & - Unmarshal needs a pointer to write into
	if err != nil {
		fmt.Println("unmarshal error:", err)
		return
	}
	fmt.Printf("%+v\n", decoded) // %+v prints field names alongside values

	// --- Unmarshaling into a generic map when you don't know the shape in advance ---
	var generic map[string]interface{}
	json.Unmarshal([]byte(jsonInput), &generic)
	fmt.Println(generic["name"], generic["age"]) // numbers decode as float64 by default!

	// --- Slices of structs work the same way ---
	people := []Person{
		{Name: "A", Age: 1},
		{Name: "B", Age: 2},
	}
	listJSON, _ := json.Marshal(people)
	fmt.Println(string(listJSON))
}
