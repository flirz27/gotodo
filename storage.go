package main

import (
	"os"
	"encoding/json"
	"path/filepath"
)

func loadTaskStore() (*TaskStore, error) {
	pathString, err := os.UserHomeDir()
	if err != nil {
		return NewTaskStore(), err
	}
	pathString = filepath.Join(pathString, ".goTodoTool", "tasks.json")
	file, err := os.ReadFile(pathString)
	if err != nil {
		if os.IsNotExist(err) {
			println("Task file does not exist, creating new task store")
			return NewTaskStore(), nil
		}
		println("Error reading task file:", err.Error())
		return nil, err
	}
	TaskStore := NewTaskStore()
	err = json.Unmarshal(file, TaskStore)
	if err != nil {
		println("Error unmarshalling task file:", err.Error())
		return nil, err
	}
	return TaskStore, nil
}

func saveTaskStore(taskStore *TaskStore) error {
	pathString, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	pathString = filepath.Join(pathString, ".goTodoTool", "tasks.json")
	data, err := json.Marshal(taskStore)
	if err != nil {
		println("Error marshalling task file:", err.Error())
		return err
	}

	err = os.MkdirAll(filepath.Dir(pathString), 0755)
	if err != nil {
		if !os.IsExist(err) {
			println("Error creating directory:", err.Error())
			return err
		}
	}
	
	err = os.WriteFile(pathString, data, 0644)
	if err != nil {
		println("Error writing task file:", err.Error())
		return err
	}
	return nil
}

func (ts *TaskStore) filterTasks(status TaskStatus) []*Task {
	var filtered []*Task
	originalTasks := ts.listTasks()

	for _, task := range originalTasks {
		if task.Status == status {
			filtered = append(filtered, task)
		}
	}
	return filtered
}
