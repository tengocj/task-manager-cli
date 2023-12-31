# Task Manager CLI

Little JSON-backed to-do list for keeping track of listings, shipping and
other random tasks.

```bash
go run . add --file /tmp/tasks.json "List old sneakers on marketplace"
go run . add --file /tmp/tasks.json "Ship sold pair to buyer"
go run . list --file /tmp/tasks.json
go run . done --file /tmp/tasks.json 1
go run . clear --file /tmp/tasks.json
```

Commands are `add`, `list`, `done`, `reopen`, `edit`, `remove` and `clear`.
`list` can filter with `--status`, search with `--search`, or sort with
`--sort` and `--reverse`. `clear` removes finished tasks.

Tasks get the next id after the highest current one, so removing the last task
lets its number be reused. Titles have extra spaces trimmed and collapsed. The
file defaults to `tasks.json`; a missing file starts empty.

There's a sample list in `examples/`:

```bash
go run . list --file examples/sample_tasks.json
```

Tests: `go test ./...`.
