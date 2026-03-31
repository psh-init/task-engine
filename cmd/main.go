package main

import (
	"fmt"
	"os"
	"time"

	"github.com/psh-init/task-engine/internal"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: go run cmd/main.go add \"Task Name\"")
		return
	}

	command := os.Args[1]
	taskTitle := os.Args[2]

	if command == "add" {
		newTask := internal.Task{
			ID:        1, // We will auto-increment this later
			Title:     taskTitle,
			Completed: false,
			CreatedAt: time.Now(),
		}

		// Create a slice and add our task
		tasks := []internal.Task{newTask}

		err := internal.SaveTasks("tasks.json", tasks)
		if err != nil {
			fmt.Println("Error saving task:", err)
			return
		}
		fmt.Printf("✅ Task added: %s\n", taskTitle)
	}
}
