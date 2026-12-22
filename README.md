# goTodo

A command-line task manager written in Go. Create tasks, assign priorities and due dates, mark tasks as completed, and filter them by status.

This project was built while learning Go and uses only the standard library.

## Features

- Add, list, complete, and remove tasks.
- Three priority levels (low, medium, and high).
- Optional due dates.
- Status filtering and colored terminal output.
- Persistent JSON storage that preserves insertion order.

## Installation

Requires Go 1.27.3 or later.

Clone the repository and run the following command from its root directory.

```bash
go install .
```

The `gotodo` command is available from any directory when the Go binary installation directory is on your `PATH`. This defaults to `$(go env GOPATH)/bin`. If `GOBIN` is set, Go uses that directory instead.

You can also run the application directly from the source code.

```bash
go run . list
```

## Commands

| Command | Description |
| --- | --- |
| `gotodo add [flags] <title> <description>` | Add a task |
| `gotodo list [flags]` | List tasks |
| `gotodo done <id>` | Mark a task as completed |
| `gotodo rm <id>` | Remove a task |
| `gotodo clear` | Remove all tasks |

### Flags

| Flag | Command | Accepted values | Default |
| --- | --- | --- | --- |
| `--priority` | `add` | `low`, `medium`, `high` | `medium` |
| `--due` | `add` | Date in `YYYY-MM-DD` format | No due date |
| `--filter` | `list` | `all`, `done`, `in-progress`, `not-started` | `all` |

When adding a task, place flags before the title and description. Enclose text containing spaces in quotes. New tasks have the `Not Started` status. The `done` command changes their status to `Done`.

## Usage example

This example starts with an empty task list.

```bash
# Add a high-priority task with a due date
gotodo add --priority high --due 2026-12-25 "Learn Go" "Study interfaces"

# Add a task with the default priority
gotodo add "Write tests" "Test TaskStore"

# List all tasks
gotodo list
```

The terminal displays the following task list.

```text
Task ID: 0, Name: Learn Go, Text: Study interfaces, Status: Not Started, Priority: High, Due: 2026-12-25
Task ID: 1, Name: Write tests, Text: Test TaskStore, Status: Not Started, Priority: Medium
```

Statuses and priorities are displayed in color in the terminal.

```bash
# Mark a task as completed
gotodo done 0

# List completed tasks
gotodo list --filter done

# List tasks that have not been started
gotodo list --filter not-started

# Remove a task by ID
gotodo rm 0
```

Use the task IDs displayed by the `list` command.

## Data storage

The application stores tasks in the following JSON file.

```text
~/.goTodoTool/tasks.json
```

The file is created the first time data is saved. Tasks, statuses, priorities, due dates, and insertion order are restored when the application is restarted.

Internally, the task store uses a map for ID-based lookup and a slice of IDs to preserve insertion order. The store supports up to 1,000 tasks. IDs freed by task removal can be reused.

## Project structure

| File | Purpose |
| --- | --- |
| `main.go` | CLI command and flag handling, terminal output |
| `task.go` | Task model, statuses, priorities, and task store operations |
| `storage.go` | JSON file storage and task filtering |
| `task_test.go` | Tests for task store operations, validation, and formatting |
| `storage_test.go` | Tests for saving, loading, and storage error handling |
| `go.mod` | Go module definition |

## Development

Format the code and run the standard Go checks and tests.

```bash
go fmt ./...
go vet ./...
go test -v -cover ./...
```

If golangci-lint is installed, run the linter as well.

```bash
golangci-lint run ./...
```

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE).
