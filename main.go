package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) < 2 {
		println("Usage: go run main.go <task_file>")
		return
	}

	taskStore, err := loadTaskStore()
	if err != nil {
		println("Error loading task store:", err.Error())
		return
	}

	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) != 4 {
			println("Usage: go run main.go <task_title> add <task description>")
			return
		}
		newTask := newTask(os.Args[2], os.Args[3])
		err := taskStore.addTask(newTask)
		if err != nil {
			println("Error adding task:", err.Error())
			return
		}
		SaveErr := saveTaskStore(taskStore)
		if SaveErr != nil {
			println("Error saving task store:", SaveErr.Error())
			return
		}
	case "list":
		{
			if len(os.Args) != 2 {
				println("Usage: go run main.go <task_file> list")
				return
			}
			list := taskStore.listTasks()
			for _, task := range list {
				fmt.Printf("Task ID: %d, Name: %s, Text: %s, Status: %s\n", task.ID, task.TaskName, task.TaskText, task.Status)
			}

		}
	case "done":
		{
			if len(os.Args) != 3 {
				println("Usage: go run main.go <task_file> done <task_id>")
				return
			}
			taskID, err := strconv.Atoi(os.Args[2])
			if err != nil {
				println("Invalid task ID")
				return
			}
			err = taskStore.doneTask(taskID)
			if err != nil {
				println("Error marking task as done:", err.Error())
				return
			}
			SaveErr := saveTaskStore(taskStore)
			if SaveErr != nil {
				println("Error saving task store:", SaveErr.Error())
				return
			}
		}
	case "rm":
		{
			if len(os.Args) != 3 {
				println("Usage: go run main.go <task_file> rm <task_id>")
				return
			}
			taskID, err := strconv.Atoi(os.Args[2])
			if err != nil {
				println("Invalid task ID")
				return
			}
			err = taskStore.removeTask(taskID)
			if err != nil {
				println("Error removing task:", err.Error())
				return
			}
			SaveErr := saveTaskStore(taskStore)
			if SaveErr != nil {
				println("Error saving task store:", SaveErr.Error())
				return
			}
		}
	case "clear":
		{
			if len(os.Args) != 2 {
				println("Usage: go run main.go <task_file> clear")
				return
			}
			taskStore.clearTasks()
			SaveErr := saveTaskStore(taskStore)
			if SaveErr != nil {
				println("Error saving task store:", SaveErr.Error())
				return
			}
		}
	default:
		println("Unknown command:", command)
		return
	}

}
