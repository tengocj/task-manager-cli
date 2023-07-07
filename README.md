# Task Manager CLI

A small command-line to-do list written in Go. Tasks can be created, listed,
filtered and marked as done, and are saved to a local JSON file between runs.

## Prerequisites

- Go 1.21 or newer (standard library only)

## Usage

Tasks are stored in `tasks.json` unless `--file` is given.

```bash
# Create tasks
go run . add "Buy sneaker cleaner"
go run . add --file /tmp/demo-tasks.json "List old sneakers on marketplace"
go run . add --file /tmp/demo-tasks.json "Ship sold pair to buyer"

# List tasks (all, pending, or done)
go run . list --file /tmp/demo-tasks.json
go run . list --file /tmp/demo-tasks.json --status pending

# Mark a task as done
go run . done --file /tmp/demo-tasks.json 1
```

Task titles are trimmed and repeated spaces are collapsed. Each new task gets
the next integer id. Completing an unknown or already completed task prints an
error.

### Sample output

Using the synthetic file in `examples/sample_tasks.json`:

```text
$ go run . list --file examples/sample_tasks.json
[x] 1. List old sneakers on marketplace
[ ] 2. Take photos of Dunk Low Panda
[ ] 3. Ship sold pair to buyer
1 of 3 tasks done.

$ go run . done --file /tmp/demo-tasks.json 1
Completed #1: List old sneakers on marketplace
```

## Data format

`tasks.json` stores `{"tasks": [{"id": 1, "title": "...", "done": false}]}`.
A missing file is treated as an empty list; malformed JSON, duplicate ids or
empty titles produce a clear error and the file is left untouched. Writes use
a temporary file plus rename so a failed save does not corrupt existing tasks.

## Tests

```bash
go test ./...
go vet ./...
```

## Limitations

- Single user, single local task file; no priorities, due dates, tags or notes.
- Tasks can be added and completed, but not renamed, reopened or deleted.
- No locking for two processes writing the same file at the same time.
