package main

import "fmt"

func main() {
	// --- Go has exactly ONE loop keyword: `for`. No while, no do-while, no foreach keyword. ---
	// `for` just has several forms depending on what you put in the header.

	// 1) Classic three-part for (init; condition; post) - like C
	for i := 0; i < 3; i++ {
		fmt.Println("classic:", i)
	}

	// 2) "while" loop - just drop the init/post, keep the condition
	count := 0
	for count < 3 {
		fmt.Println("while-style:", count)
		count++
	}

	// 3) Infinite loop - drop everything, use break to exit
	n := 0
	for {
		if n >= 3 {
			break
		}
		fmt.Println("infinite+break:", n)
		n++
	}

	// 4) range - Go's "foreach". Works over arrays, slices, maps, strings, channels.
	nums := []int{10, 20, 30}
	for index, value := range nums {
		fmt.Println(index, value)
	}

	// If you don't need the index, use `_` (the blank identifier) - Go forces you
	// to acknowledge unused values rather than silently ignoring them.
	for _, value := range nums {
		fmt.Println("value only:", value)
	}

	// range over a string iterates RUNES (Unicode code points), giving you the
	// byte offset as the index - not necessarily sequential 0,1,2,... for multi-byte chars.
	for i, r := range "héllo" {
		fmt.Printf("byte offset %d: %c\n", i, r)
	}

	// --- continue / break / labeled break (for nested loops) ---
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if j == 1 {
				continue outer // jumps to the next iteration of the OUTER loop
			}
			if i == 2 {
				break outer // breaks out of BOTH loops at once
			}
			fmt.Println(i, j)
		}
	}
}
