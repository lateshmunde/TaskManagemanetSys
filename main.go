package main

import (
	"fmt"

	"task-management-system/manager"
	"task-management-system/storage"
)

func main() {
	// initialize storage
	store := &storage.FileStorage{
		FileName: "tasks.json",
	}

	// initialize manager
	tm, err := manager.NewManager(store)
	if err != nil {
		fmt.Println("failed to start:", err)
		return
	}

	for {
		fmt.Println("\n1. Add Task")
		fmt.Println("2. List Tasks")
		fmt.Println("3. Complete Task")
		fmt.Println("4. Exit")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {

		case 1: // Add Task
			var id int
			var title string

			fmt.Print("Task ID: ")
			fmt.Scan(&id)

			fmt.Print("Title: ")
			fmt.Scan(&title) // reads single word only

			err := tm.AddTask(id, title)
			if err != nil {
				fmt.Println("error:", err)
				continue
			}

			fmt.Println("task added")

		case 2: // List Tasks
			tm.ListTasks()

		case 3: // Complete Task
			var id int

			fmt.Print("Task ID: ")
			fmt.Scan(&id)

			err := tm.CompleteTask(id)
			if err != nil {
				fmt.Println("error:", err)
				continue
			}

			fmt.Println("task completed")

		case 4: // Exit
			fmt.Println("Exiting...")
			return

		default:
			fmt.Println("invalid option")
		}
	}
}
