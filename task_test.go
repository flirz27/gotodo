package main

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func addTestTask(t *testing.T, ts *TaskStore, name string) *Task {
	t.Helper()

	task, err := NewTask(name, "Test description", "medium", nil)
	if err != nil {
		t.Fatalf("create task %q: %v", name, err)
	}
	if err := ts.addTask(task); err != nil {
		t.Fatalf("add task %q: %v", name, err)
	}
	return task
}

func assertTaskIDs(t *testing.T, tasks []*Task, want []int) {
	t.Helper()

	got := make([]int, 0, len(tasks))
	for _, task := range tasks {
		if task == nil {
			t.Fatal("task list contains a nil task")
		}
		got = append(got, task.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("task IDs = %v, want %v", got, want)
	}
}

func assertStoreOrder(t *testing.T, ts *TaskStore, want []int) {
	t.Helper()

	if len(ts.Tasks) != len(want) {
		t.Errorf("task count = %d, want %d", len(ts.Tasks), len(want))
	}
	if !slices.Equal(ts.TaskOrder, want) {
		t.Errorf("TaskOrder = %v, want %v", ts.TaskOrder, want)
	}
	assertTaskIDs(t, ts.listTasks(), want)
}

func TestAddTask(t *testing.T) {
	ts := NewTaskStore()
	newTask, err := NewTask("Test Task", "This is a test task", "medium", nil)
	if err != nil {
		t.Fatalf("Failed to create new task: %v", err)
	}
	if err := ts.addTask(newTask); err != nil {
		t.Fatalf("Failed to add task: %v", err)
	}

	addedTask, err := ts.getTask(0)
	if err != nil {
		t.Fatalf("Failed to get task: %v", err)
	}
	if addedTask == nil {
		t.Fatal("getTask returned a nil task")
	}
	if addedTask.TaskName != "Test Task" {
		t.Errorf("Expected task title 'Test Task', got %q", addedTask.TaskName)
	}
	if addedTask.TaskText != "This is a test task" {
		t.Errorf("Unexpected task description: %q", addedTask.TaskText)
	}
	if addedTask.ID != 0 {
		t.Errorf("Expected task ID 0, got %d", addedTask.ID)
	}
	if addedTask.Status != Task_not_started {
		t.Errorf("Expected task status 'not started', got %s", addedTask.Status)
	}
	if addedTask.Priority != Medium_priority {
		t.Errorf("Expected medium priority, got %s", addedTask.Priority)
	}
	if addedTask.Due != nil {
		t.Errorf("Expected no deadline, got %v", addedTask.Due)
	}
	assertStoreOrder(t, ts, []int{0})
}

func TestRemoveTask(t *testing.T) {
	ts := NewTaskStore()
	first := addTestTask(t, ts, "First")
	middle := addTestTask(t, ts, "Middle")
	last := addTestTask(t, ts, "Last")

	if err := ts.removeTask(middle.ID); err != nil {
		t.Fatalf("remove task: %v", err)
	}
	if task, err := ts.getTask(middle.ID); err == nil || task != nil {
		t.Errorf("get removed task: task = %v, error = %v", task, err)
	}
	assertStoreOrder(t, ts, []int{0, 2})

	if err := ts.removeTask(middle.ID); err == nil {
		t.Error("removing a missing task should return an error")
	}
	assertStoreOrder(t, ts, []int{0, 2})

	replacement := addTestTask(t, ts, "Replacement")
	if replacement.ID != middle.ID {
		t.Errorf("reused ID = %d, want %d", replacement.ID, middle.ID)
	}
	assertStoreOrder(t, ts, []int{0, 2, 1})

	if ts.Tasks[0] != first || ts.Tasks[2] != last || ts.Tasks[1] != replacement {
		t.Error("adding a replacement changed existing tasks")
	}
}

func TestDoneTask(t *testing.T) {
	tests := []struct {
		name   string
		status TaskStatus
	}{
		{name: "not started", status: Task_not_started},
		{name: "in progress", status: Task_in_progress},
		{name: "already done", status: Task_done},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := NewTaskStore()
			task := addTestTask(t, ts, "Task")
			task.Status = tt.status

			if err := ts.doneTask(task.ID); err != nil {
				t.Fatalf("complete task: %v", err)
			}
			if task.Status != Task_done {
				t.Errorf("status = %s, want Done", task.Status)
			}
			assertStoreOrder(t, ts, []int{0})
		})
	}

	t.Run("missing ID", func(t *testing.T) {
		ts := NewTaskStore()
		task := addTestTask(t, ts, "Existing")

		if err := ts.doneTask(-1); err == nil {
			t.Error("completing a missing task should return an error")
		}
		if task.Status != Task_not_started {
			t.Errorf("existing task status changed to %s", task.Status)
		}
		assertStoreOrder(t, ts, []int{0})
	})
}

func TestFilterTasks(t *testing.T) {
	ts := NewTaskStore()
	first := addTestTask(t, ts, "First")
	middle := addTestTask(t, ts, "Middle")
	inProgress := addTestTask(t, ts, "In progress")
	done := addTestTask(t, ts, "Done")
	addTestTask(t, ts, "Not started")

	first.Status = Task_done
	inProgress.Status = Task_in_progress
	done.Status = Task_done

	if err := ts.removeTask(middle.ID); err != nil {
		t.Fatalf("remove middle task: %v", err)
	}
	replacement := addTestTask(t, ts, "Replacement")
	replacement.Status = Task_done

	tests := []struct {
		name   string
		status TaskStatus
		want   []int
	}{
		{name: "done", status: Task_done, want: []int{0, 3, 1}},
		{name: "in progress", status: Task_in_progress, want: []int{2}},
		{name: "not started", status: Task_not_started, want: []int{4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertTaskIDs(t, ts.filterTasks(tt.status), tt.want)
			assertStoreOrder(t, ts, []int{0, 2, 3, 4, 1})
		})
	}

	t.Run("no matching tasks", func(t *testing.T) {
		empty := NewTaskStore()
		addTestTask(t, empty, "Not started")
		assertTaskIDs(t, empty.filterTasks(Task_done), nil)
	})
}

func TestClearTasks(t *testing.T) {
	ts := NewTaskStore()
	addTestTask(t, ts, "First")
	addTestTask(t, ts, "Second")

	ts.clearTasks()
	assertStoreOrder(t, ts, nil)

	if _, err := ts.getTask(0); err == nil {
		t.Error("cleared task should no longer be accessible")
	}

	task := addTestTask(t, ts, "After clear")
	if task.ID != 0 {
		t.Errorf("ID after clear = %d, want 0", task.ID)
	}
	assertStoreOrder(t, ts, []int{0})
}

func TestAddTaskErrors(t *testing.T) {
	t.Run("nil task", func(t *testing.T) {
		ts := NewTaskStore()

		if err := ts.addTask(nil); err == nil {
			t.Error("adding nil should return an error")
		}
		assertStoreOrder(t, ts, nil)
	})

	t.Run("duplicate task", func(t *testing.T) {
		ts := NewTaskStore()
		task := addTestTask(t, ts, "Existing")

		if err := ts.addTask(task); err == nil {
			t.Error("adding the same task twice should return an error")
		}
		assertStoreOrder(t, ts, []int{0})
		if task.ID != 0 || ts.Tasks[0] != task {
			t.Error("existing task changed after duplicate insertion")
		}
	})

	t.Run("description length", func(t *testing.T) {
		ts := NewTaskStore()
		task, err := NewTask("At limit", strings.Repeat("x", MaxTaskTextSize), "medium", nil)
		if err != nil {
			t.Fatalf("create task: %v", err)
		}
		if err := ts.addTask(task); err != nil {
			t.Fatalf("description at the limit should be accepted: %v", err)
		}

		tooLong, err := NewTask("Too long", strings.Repeat("x", MaxTaskTextSize+1), "medium", nil)
		if err != nil {
			t.Fatalf("create task: %v", err)
		}
		if err := ts.addTask(tooLong); err == nil {
			t.Error("description exceeding the limit should be rejected")
		}
		if tooLong.ID != -1 {
			t.Errorf("rejected task ID = %d, want -1", tooLong.ID)
		}
		assertStoreOrder(t, ts, []int{0})
	})

	t.Run("capacity limit", func(t *testing.T) {
		ts := NewTaskStore()
		wantIDs := make([]int, MaxTaskID)

		for id := range wantIDs {
			task := addTestTask(t, ts, "Task")
			if task.ID != id {
				t.Fatalf("task ID = %d, want %d", task.ID, id)
			}
			wantIDs[id] = id
		}
		assertStoreOrder(t, ts, wantIDs)

		extra, err := NewTask("Extra", "Description", "medium", nil)
		if err != nil {
			t.Fatalf("create extra task: %v", err)
		}
		if err := ts.addTask(extra); err == nil {
			t.Error("adding a task to a full store should return an error")
		}
		if extra.ID != -1 {
			t.Errorf("rejected task ID = %d, want -1", extra.ID)
		}
		assertStoreOrder(t, ts, wantIDs)

		reusedID := MaxTaskID / 2
		if err := ts.removeTask(reusedID); err != nil {
			t.Fatalf("free a slot: %v", err)
		}
		if err := ts.addTask(extra); err != nil {
			t.Fatalf("add task after freeing a slot: %v", err)
		}
		if extra.ID != reusedID {
			t.Errorf("reused ID = %d, want %d", extra.ID, reusedID)
		}
		wantIDs = append(slices.Delete(wantIDs, reusedID, reusedID+1), reusedID)
		assertStoreOrder(t, ts, wantIDs)
	})
}

func TestNewTask(t *testing.T) {
	deadline := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		priority string
		want     Priority
		due      *time.Time
		wantErr  bool
	}{
		{name: "low", priority: "low", want: Low_priority},
		{name: "medium", priority: "medium", want: Medium_priority},
		{name: "high with deadline", priority: "high", want: High_priority, due: &deadline},
		{name: "unknown priority", priority: "urgent", wantErr: true},
		{name: "empty priority", priority: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task, err := NewTask("Title", "Description", tt.priority, tt.due)
			if tt.wantErr {
				if err == nil || task != nil {
					t.Errorf("invalid priority: task = %v, error = %v", task, err)
				}
				return
			}
			if err != nil || task == nil {
				t.Fatalf("create task: task = %v, error = %v", task, err)
			}

			if task.ID != -1 {
				t.Errorf("ID = %d, want -1", task.ID)
			}
			if task.TaskName != "Title" || task.TaskText != "Description" {
				t.Errorf("unexpected title or description: %+v", task)
			}
			if task.Status != Task_not_started {
				t.Errorf("status = %s, want Not Started", task.Status)
			}
			if task.Priority != tt.want {
				t.Errorf("priority = %s, want %s", task.Priority, tt.want)
			}
			if !reflect.DeepEqual(task.Due, tt.due) {
				t.Errorf("deadline = %v, want %v", task.Due, tt.due)
			}
		})
	}
}

func TestTaskFormatting(t *testing.T) {
	tests := []struct {
		name  string
		value fmt.Stringer
		want  string
	}{
		{name: "done", value: Task_done, want: "\x1b[32mDone\x1b[0m"},
		{name: "in progress", value: Task_in_progress, want: "\x1b[33mIn Progress\x1b[0m"},
		{name: "not started", value: Task_not_started, want: "\x1b[31mNot Started\x1b[0m"},
		{name: "unknown status", value: TaskStatus(-1), want: "Unknown"},
		{name: "low priority", value: Low_priority, want: "\x1b[32mLow\x1b[0m"},
		{name: "medium priority", value: Medium_priority, want: "\x1b[33mMedium\x1b[0m"},
		{name: "high priority", value: High_priority, want: "\x1b[31mHigh\x1b[0m"},
		{name: "unknown priority", value: Priority(-1), want: "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.value.String(); got != tt.want {
				t.Errorf("formatted value = %q, want %q", got, tt.want)
			}
		})
	}
}
