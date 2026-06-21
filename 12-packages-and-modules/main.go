package main

import (
	"fmt"

	// Import path = <module path>/<folder path>. Our go.mod (at the repo root)
	// declares `module golang-roadmap`, so the mathutils package living at
	// 12-packages-and-modules/mathutils/ is imported using that full path below.
	"golang-roadmap/12-packages-and-modules/mathutils"
)

func main() {
	fmt.Println(mathutils.Square(5))           // exported function, usable from here
	fmt.Println(mathutils.Cube(3))
	fmt.Println(mathutils.IncrementedSquare(4)) // (4+1)^2 = 25

	// mathutils.helper(4) // <- compile error: helper is unexported, not visible outside its package

	// --- Module recap ---
	// - One go.mod per module (this whole repo is ONE module for simplicity).
	// - Real-world projects sometimes split large codebases into multiple modules,
	//   but a single module with multiple packages (folders) is the common case
	//   and exactly what's demonstrated here.
	// - `go mod tidy` adds/removes entries in go.mod as you add/remove external
	//   (non-stdlib) imports - we don't have any external deps in this roadmap,
	//   so go.mod here only ever needs the module name + Go version.
	// - Package name == folder name by convention (mathutils/ contains `package mathutils`).
}
