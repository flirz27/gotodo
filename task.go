package main

import (
	"fmt"
	"time"
)

const (
	MaxTaskID       = 1000
	MaxTaskTextSize = 1024
)

const (
	Low_priority Priority = iota
	Medium_priority
	High_priority
)

type Priority int
func (p Priority) String() string {
	switch p {
	case 0:
		return "\x1b[32mLow\x1b[0m"
	case 1:
		return "\x1b[33mMedium\x1b[0m"
	case 2:
		return "\x1b[31mHigh\x1b[0m"
	default:
		return "Unknown"
	}
}

const (
	Task_done TaskStatus = iota
	Task_in_progress
	Task_not_started
)

type TaskStatus int 
func (ts TaskStatus) String() string {
	switch ts {
	case Task_done:
		return "\x1b[32mDone\x1b[0m"
	case Task_in_progress:
		return "\x1b[33mIn Progress\x1b[0m"
	case Task_not_started:
		return "\x1b[31mNot Started\x1b[0m"
	default:
		return "Unknown"
	}
}

type Task struct {
	ID       int
	Priority Priority
	Status   TaskStatus
	TaskName string
	TaskText string
	Due      *time.Time
}

type TaskStore struct {
	Tasks     map[int]*Task
	TaskOrder []int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		Tasks:     make(map[int]*Task),
		TaskOrder: make([]int, 0),
	}
}

func (ts *TaskStore) findNextID() int {
	for i := 0; i < MaxTaskID; i++ {
		if _, exists := ts.Tasks[i]; !exists {
			return i
		}
	}
	return -1
}

func (ts *TaskStore) addTask(task *Task) error {
	if(task == nil) {
		return fmt.Errorf("task is nil")
	}
	if len(task.TaskText) > MaxTaskTextSize {
		return fmt.Errorf("task text exceeds maximum size of %d characters", MaxTaskTextSize)
	}
	if(task.ID != -1){
		return fmt.Errorf("adding same task twice")
	}
	nextID := ts.findNextID()
	if nextID == -1 {
		return fmt.Errorf("maximum number of tasks reached")
	}
	ts.TaskOrder = append(ts.TaskOrder, nextID)
	ts.Tasks[nextID] = task
	task.ID = nextID
	
	return nil
}

func (ts *TaskStore) getTask(id int) (*Task, error) {
	task, exists := ts.Tasks[id]
	if !exists {
		return nil, fmt.Errorf("task with ID %d not found", id)
	}
	return task, nil
}

func (ts *TaskStore) removeTask(id int) error {
	_, exists := ts.Tasks[id]
	if !exists {
		return fmt.Errorf("task with ID %d not found", id)
	}
	delete(ts.Tasks, id)
	for i, taskID := range ts.TaskOrder {
		if taskID == id {
			ts.TaskOrder = append(ts.TaskOrder[:i], ts.TaskOrder[i+1:]...)
			break
		}
	}
	return nil
}

func (ts *TaskStore) listTasks() []*Task {
	tasks := make([]*Task, 0, len(ts.TaskOrder))
	for _, taskID := range ts.TaskOrder {
		if task, exists := ts.Tasks[taskID]; exists {
			tasks = append(tasks, task)
		}
	}
	return tasks
}

func (ts *TaskStore) clearTasks() {
	ts.Tasks = make(map[int]*Task)
	ts.TaskOrder = make([]int, 0)
}

func newTask(taskName string, taskText string, priority string, due *time.Time) (*Task, error) {
	new_prioroty := Low_priority
	switch priority {
	case "low":
		new_prioroty = Low_priority
	case "medium":
		new_prioroty = Medium_priority
	case "high":
		new_prioroty = High_priority
	default:
		return nil, fmt.Errorf("invalid priority: %s", priority)
	}
	
	return &Task{
		ID:       -1,
		Status:   Task_not_started,
		TaskName: taskName,
		TaskText: taskText,
		Priority: new_prioroty,
		Due:      due,
	}, nil
}

func (ts *TaskStore) doneTask(id int) error {
	t, err := ts.getTask(id)
	if err != nil {
		return err
	}
	if(t == nil){
		return fmt.Errorf("cannot done nil task")
	}
	if( t.Status == Task_in_progress || t.Status == Task_not_started){
		t.Status = Task_done
	}
	return nil
}
