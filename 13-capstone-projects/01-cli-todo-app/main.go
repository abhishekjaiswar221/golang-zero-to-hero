package main

// A small CLI to-do app, persisted to a JSON file. Pulls together: structs,
// slices, JSON encode/decode, file I/O, error handling, and os.Args parsing -
// i.e. nearly everything from folders 01-07 and 10, in one real program.
//
// Usage:
//   go run ./13-capstone-projects/01-cli-todo-app/ add "Buy milk"
//   go run ./13-capstone-projects/01-cli-todo-app/ list
//   go run ./13-capstone-projects/01-cli-todo-app/ done 1
//   go run ./13-capstone-projects/01-cli-todo-app/ remove 1

import (
	"encoding/json"
	"fmt"
	"os"
)

const dataFile = "todos.json"

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

func loadTodos() ([]Todo, error) {
	data, err := os.ReadFile(dataFile)
	if os.IsNotExist(err) {
		return []Todo{}, nil // first run - no file yet is not an error condition here
	}
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dataFile, err)
	}

	var todos []Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", dataFile, err)
	}
	return todos, nil
}

func saveTodos(todos []Todo) error {
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding todos: %w", err)
	}
	if err := os.WriteFile(dataFile, data, 0644); err != nil {
		return fmt.Errorf("writing %s: %w", dataFile, err)
	}
	return nil
}

func nextID(todos []Todo) int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: todo <add|list|done|remove> [args]")
		os.Exit(1)
	}

	todos, err := loadTodos()
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("usage: todo add \"task text\"")
			return
		}
		newTodo := Todo{ID: nextID(todos), Text: os.Args[2], Done: false}
		todos = append(todos, newTodo)
		fmt.Printf("added #%d: %s\n", newTodo.ID, newTodo.Text)

	case "list":
		if len(todos) == 0 {
			fmt.Println("no todos yet - add one with: todo add \"task text\"")
		}
		for _, t := range todos {
			status := " "
			if t.Done {
				status = "x"
			}
			fmt.Printf("[%s] #%d %s\n", status, t.ID, t.Text)
		}
		return // list doesn't modify state, no need to save

	case "done", "remove":
		if len(os.Args) < 3 {
			fmt.Printf("usage: todo %s <id>\n", command)
			return
		}
		var id int
		if _, err := fmt.Sscanf(os.Args[2], "%d", &id); err != nil {
			fmt.Println("invalid id:", os.Args[2])
			return
		}

		found := false
		var updated []Todo
		for _, t := range todos {
			if t.ID == id {
				found = true
				if command == "done" {
					t.Done = true
					updated = append(updated, t)
				}
				// for "remove", simply don't append it back to `updated`
				continue
			}
			updated = append(updated, t)
		}
		if !found {
			fmt.Println("no todo with id", id)
			return
		}
		todos = updated
		fmt.Printf("%s applied to #%d\n", command, id)

	default:
		fmt.Println("unknown command:", command)
		fmt.Println("usage: todo <add|list|done|remove> [args]")
		return
	}

	if err := saveTodos(todos); err != nil {
		fmt.Println("error saving:", err)
		os.Exit(1)
	}
}
