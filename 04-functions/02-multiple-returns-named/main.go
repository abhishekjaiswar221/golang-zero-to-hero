package main

import "fmt"

// --- Named return values ---
// Naming the return values pre-declares them as variables inside the function,
// AND documents what each return slot means at the signature level.
func rectangleStats(width, height float64) (area, perimeter float64) {
	area = width * height
	perimeter = 2 * (width + height)
	return // "naked return" - returns the current values of area and perimeter
}

// Named returns are also commonly combined with `defer` to adjust a result
// right before the function actually returns - shown more fully in lesson 05 (defer).
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	result = a / b // if b == 0, this panics with "division by zero"
	return
}

func main() {
	area, perimeter := rectangleStats(4, 5)
	fmt.Println(area, perimeter)

	res, err := safeDivide(10, 2)
	fmt.Println(res, err)

	res, err = safeDivide(10, 0)
	fmt.Println(res, err) // err is non-nil, function didn't crash the program

	// Style note: naked returns are convenient but can hurt readability in longer
	// functions - idiomatic Go tends to use them only in short functions like above.
}
