package main

import (
	"fmt"
	"os"
)

func main() {
	// --- Writing a file ---
	content := []byte("Hello from Go!\nThis is line two.\n")
	tmpFile := "demo_output.txt"

	err := os.WriteFile(tmpFile, content, 0644) // 0644 = Unix file permission bits
	if err != nil {
		fmt.Println("write error:", err)
		return
	}
	defer os.Remove(tmpFile) // clean up after this program finishes (defer runs at func exit)

	// --- Reading a whole file at once (fine for small files) ---
	data, err := os.ReadFile(tmpFile)
	if err != nil {
		fmt.Println("read error:", err)
		return
	}
	fmt.Println(string(data)) // ReadFile returns []byte - convert to string to print as text

	// --- os.Args: command-line arguments (os.Args[0] is the program name itself) ---
	fmt.Println("program was run with args:", os.Args)

	// --- Environment variables ---
	path, exists := os.LookupEnv("PATH")
	if exists {
		fmt.Println("PATH is set, length:", len(path))
	}

	// --- Reading/writing larger files incrementally uses os.Open + the io package, e.g.: ---
	//   f, err := os.Open("big.txt")
	//   defer f.Close()
	//   scanner := bufio.NewScanner(f)
	//   for scanner.Scan() { fmt.Println(scanner.Text()) }
	// This streams line-by-line instead of loading the whole file into memory -
	// worth knowing exists, even though the small-file ReadFile/WriteFile shown
	// above covers most learning exercises.

	// --- os.Exit and exit codes ---
	// os.Exit(0) would terminate immediately WITHOUT running deferred calls -
	// unlike a normal return from main(). Avoid os.Exit unless you specifically
	// need a non-zero exit code for shell scripting purposes.
}
