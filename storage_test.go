package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func useTempHome(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)

	home, err := os.UserHomeDir()
	if err != nil || home != dir {
		t.Fatalf("temporary home directory not in use: home = %q, error = %v", home, err)
	}
	return dir
}

func writeTestTaskFile(t *testing.T, content string) string {
	t.Helper()

	dir := filepath.Join(useTempHome(t), ".goTodoTool")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("create test storage directory: %v", err)
	}
	path := filepath.Join(dir, "tasks.json")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write test task file: %v", err)
	}
	return path
}

func TestSaveLoadTaskStore(t *testing.T) {
	home := useTempHome(t)
	ts := NewTaskStore()

	first := addTestTask(t, ts, "First")
	middle := addTestTask(t, ts, "Middle")
	last := addTestTask(t, ts, "Last")
	last.Status = Task_in_progress

	if err := ts.doneTask(first.ID); err != nil {
		t.Fatalf("complete first task: %v", err)
	}
	if err := ts.removeTask(middle.ID); err != nil {
		t.Fatalf("remove middle task: %v", err)
	}

	deadline := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	replacement, err := NewTask("С дедлайном", "Описание задачи", "high", &deadline)
	if err != nil {
		t.Fatalf("create task with deadline: %v", err)
	}
	if err := ts.addTask(replacement); err != nil {
		t.Fatalf("add task with deadline: %v", err)
	}

	if err := saveTaskStore(ts); err != nil {
		t.Fatalf("save task store: %v", err)
	}
	path := filepath.Join(home, ".goTodoTool", "tasks.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("task file was not created: %v", err)
	}

	loaded, err := loadTaskStore()
	if err != nil || loaded == nil {
		t.Fatalf("load task store: store = %v, error = %v", loaded, err)
	}
	assertStoreOrder(t, loaded, []int{0, 2, 1})

	for _, want := range ts.listTasks() {
		got, err := loaded.getTask(want.ID)
		if err != nil {
			t.Fatalf("get restored task %d: %v", want.ID, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("restored task %d = %+v, want %+v", want.ID, got, want)
		}
	}

	loaded.clearTasks()
	if err := saveTaskStore(loaded); err != nil {
		t.Fatalf("save cleared store: %v", err)
	}
	empty, err := loadTaskStore()
	if err != nil || empty == nil {
		t.Fatalf("reload cleared store: store = %v, error = %v", empty, err)
	}
	assertStoreOrder(t, empty, nil)
	addTestTask(t, empty, "After reload")
	assertStoreOrder(t, empty, []int{0})
}

func TestLoadMissingFile(t *testing.T) {
	home := useTempHome(t)

	ts, err := loadTaskStore()
	if err != nil || ts == nil {
		t.Fatalf("first load: store = %v, error = %v", ts, err)
	}
	assertStoreOrder(t, ts, nil)

	path := filepath.Join(home, ".goTodoTool", "tasks.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("loading without saving should leave the file absent, got error %v", err)
	}
	addTestTask(t, ts, "First task")
	assertStoreOrder(t, ts, []int{0})
}

func TestLoadInvalidJSON(t *testing.T) {
	writeTestTaskFile(t, "{")

	if _, err := loadTaskStore(); err == nil {
		t.Error("loading invalid JSON should return an error")
	}
}

func TestLoadEmptyObject(t *testing.T) {
	writeTestTaskFile(t, "{}")

	ts, err := loadTaskStore()
	if err != nil || ts == nil {
		t.Fatalf("load empty object: store = %v, error = %v", ts, err)
	}
	assertStoreOrder(t, ts, nil)
	addTestTask(t, ts, "First task")
	assertStoreOrder(t, ts, []int{0})
}

func TestSaveTaskStoreError(t *testing.T) {
	home := useTempHome(t)
	path := filepath.Join(home, ".goTodoTool")
	if err := os.WriteFile(path, []byte("existing file"), 0644); err != nil {
		t.Fatalf("create file at storage directory path: %v", err)
	}

	if err := saveTaskStore(NewTaskStore()); err == nil {
		t.Error("saving to an invalid storage directory should return an error")
	}
}

func TestStorageMissingHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	if _, err := os.UserHomeDir(); err == nil {
		t.Skip("the operating system finds the home directory without these variables")
	}

	if _, err := loadTaskStore(); err == nil {
		t.Error("loading without a home directory should return an error")
	}
	if err := saveTaskStore(NewTaskStore()); err == nil {
		t.Error("saving without a home directory should return an error")
	}
}
