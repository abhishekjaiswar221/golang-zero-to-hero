// Package mathutils demonstrates writing your own importable Go package.
// This comment directly above `package X` is a "doc comment" - `go doc mathutils`
// (or hovering in an editor) will show it.
package mathutils

// Exported (capitalized) = usable by other packages that import this one.
func Square(x int) int {
	return x * x
}

// Cube is also exported.
func Cube(x int) int {
	return x * x * x
}

// helper is unexported (lowercase) - only visible WITHIN this package.
// Other packages importing "mathutils" cannot call mathutils.helper().
func helper(x int) int {
	return x + 1
}

// IncrementedSquare uses the unexported helper internally - this is the
// standard way to hide implementation details while exposing a clean API.
func IncrementedSquare(x int) int {
	return Square(helper(x))
}
