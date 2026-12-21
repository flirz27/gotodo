package main

import (
	"fmt"
	"os"
	"strconv"
	"flag"
	"time"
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
		addFlags := flag.NewFlagSet("add", flag.ContinueOnError)
		var newTaskPriority string
		var newTaskDue string
		addFlags.StringVar(&newTaskPriority, "priority", "medium", "Task priority")
		addFlags.StringVar(&newTaskDue, "due", "", "Task due date")
		
		err = addFlags.Parse(os.Args[2:])
		if err != nil {
			println("Error parsing flags:", err.Error())
			return
		}

		if len(addFlags.Args()) != 2 {
			println("Usage: go run main.go <task_title> add <task description>")
			return
		}
		var due *time.Time
		if( ! (newTaskDue == "")){
			date, err := time.Parse("2006-01-02", newTaskDue)
			due = &date
				if err != nil {
					println("Error parsing due date:", err.Error())
					return
				}
		}
		newTask, err := newTask(addFlags.Args()[0], addFlags.Args()[1], newTaskPriority, due)
		if err != nil {
			println("Error creating task:", err.Error())
			return
		}
		err = taskStore.addTask(newTask)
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
			filter := "all"
			listFlags := flag.NewFlagSet("list", flag.ContinueOnError)
			listFlags.StringVar(&filter, "filter", "all", "Task filter")

			err = listFlags.Parse(os.Args[2:])
			if err != nil {
				println("Error parsing flags:", err.Error())
				return
			}

			if len(listFlags.Args()) != 0 {
				println("Usage: go run main.go <task_file> list")
				return
			}
			var list []*Task
			if(filter != "all"){

				var needStatus TaskStatus
				switch(filter){
					case "not-started":
						needStatus = Task_not_started
					case "in-progress":
						needStatus = Task_in_progress
					case "done":
						needStatus = Task_done
					default:
						println("Invalid filter:", filter)
						return
				}

				list = taskStore.filterTasks(needStatus)
			}else{
				list = taskStore.listTasks()
				}
			for _, task := range list {
				if(task.Due != nil){
					fmt.Printf("Task ID: %d, Name: %s, Text: %s, Status: %s, Priority: %s, Due: %s\n", task.ID, task.TaskName, task.TaskText, task.Status, task.Priority, task.Due.Format("2006-01-02"))
				} else {
					fmt.Printf("Task ID: %d, Name: %s, Text: %s, Status: %s, Priority: %s\n", task.ID, task.TaskName, task.TaskText, task.Status, task.Priority)
				}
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
