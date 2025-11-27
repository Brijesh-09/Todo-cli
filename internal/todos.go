package todos

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Todo struct {
	ID        int
	Text      string
	Completed bool
	CreatedAt string
}

var todoFile = "todos.json"

// Load todos
func Load() ([]Todo, error) {
	file, err := os.Open(todoFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Todo{}, nil
		}
		return nil, err
	}
	defer file.Close()

	var todos []Todo
	err = json.NewDecoder(file).Decode(&todos)
	return todos, err
}

// Save todos
func Save(todos []Todo) error {
	file, err := os.Create(todoFile)
	if err != nil {
		return err
	}
	defer file.Close()
	return json.NewEncoder(file).Encode(todos)
}

// Delete todo
func Delete(todos []Todo, id int) ([]Todo, error) {
	for i, t := range todos {
		if t.ID == id {
			return append(todos[:i], todos[i+1:]...), nil
		}
	}
	return todos, fmt.Errorf("todo with ID %d not found", id)
}

// Create new todo
func NewTodo(text string, todos []Todo) Todo {
	return Todo{
		ID:        len(todos) + 1,
		Text:      text,
		Completed: false,
		CreatedAt: time.Now().Format(time.RFC822),
	}
}
