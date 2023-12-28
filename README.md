# Task Manager CLI

A small command-line to-do list written in Go. Tasks can be created, edited,
listed, searched, marked as done, reopened and removed, and are saved to a local
JSON file between runs.

## Prerequisites

- Go 1.21 or newer (standard library only)

## Usage

Tasks are stored in `tasks.json` unless `--file` is given.

```bash
# Create tasks
go run . add "Buy sneaker cleaner"
go run . add --file /tmp/demo-tasks.json "List old sneakers on marketplace"
go run . add --file /tmp/demo-tasks.json "Ship sold pair to buyer"

# List tasks (all, pending, or done), search titles, and sort the results
go run . list --file /tmp/demo-tasks.json
go run . list --file /tmp/demo-tasks.json --status pending
go run . list --file /tmp/demo-tasks.json --search sneakers
go run . list --file /tmp/demo-tasks.json --status pending --search old
go run . list --file /tmp/demo-tasks.json --sort title
go run . list --file /tmp/demo-tasks.json --sort status --reverse

# Mark a task as done, reopen it, edit its title, or remove it
go run . done --file /tmp/demo-tasks.json 1
go run . reopen --file /tmp/demo-tasks.json 1
go run . edit --file /tmp/demo-tasks.json 2 Take photos for listing
go run . remove --file /tmp/demo-tasks.json 3

# Remove every completed task at once
go run . clear --file /tmp/demo-tasks.json
```

Task titles are trimmed and repeated spaces are collapsed. Each new task gets
the next integer id. Completing an unknown or already completed task prints an
error, and reopening a task that is still pending is an error too. `list`
filters can be combined; `--search` matches any part of the title and ignores
letter case. `--sort` accepts `id`, `title` or `status`. Title sorting ignores
letter case, and status sorting puts pending tasks before completed ones.
`--reverse` flips the order and needs `--sort`. `clear` deletes all completed
tasks and reports how many were removed.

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

$ go run . reopen --file /tmp/demo-tasks.json 1
Reopened #1: List old sneakers on marketplace

$ go run . edit --file /tmp/demo-tasks.json 2 Take photos of Dunk Low Panda
Updated #2: Take photos of Dunk Low Panda

$ go run . remove --file /tmp/demo-tasks.json 3
Removed #3: Ship sold pair to buyer

$ go run . clear --file /tmp/demo-tasks.json
Cleared 2 completed tasks.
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
- Ids are not reused after a task is removed, and there is no undo, including
  for `clear`.
- There is no full-text search of completed history beyond the current task
  titles.
- No locking for two processes writing the same file at the same time.
