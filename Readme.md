# Task Tracker (CmiSee)

A simple Go CLI (for https://roadmap.sh/projects/task-tracker) for managing personal tasks with local JSON storage.

## Features

- Add tasks with priority and optional due date
- List tasks with status filter, priority sort, and overdue filter
- Update task description, status, and priority
- Delete one or many tasks by ID
- Mark tasks as `in-progress` or `done`
- Search tasks by description
- Export tasks to JSON
- Import tasks from JSON with replace/merge modes and optional deduplication

## Tech Stack

- Go `1.25.0`
- [`github.com/fatih/color`](https://github.com/fatih/color) for colored CLI output
- JSON file persistence (`tasks.json`)

## Project Structure

- `main.go`: CLI entrypoint and command handlers
- `task.go`: task model, constants, ID generation, constructor
- `storage.go`: loading/saving tasks from/to `tasks.json`
- `tasks.json`: local task data file

## Getting Started

1. Install Go `1.25+`.
2. From this folder, install dependencies:

```bash
go mod tidy
```

3. Run help:

```bash
go run . help
```

Optional: build a binary

```bash
go build -o task-cli .
```

Then run:

```bash
./task-cli help
```

## Command Reference

```text
go run . <command> [arguments]
```

### `add`

```bash
go run . add "Study DBMS" --priority high --due 2026-05-01
```

Flags:

- `--priority`: `high | medium | low` (default is `medium`)
- `--due`: `YYYY-MM-DD`

### `list`

```bash
go run . list
go run . list done
go run . list --sort priority
go run . list todo --overdue --sort priority
```

Options:

- Status filter: `done | todo | in-progress`
- `--sort priority`
- `--overdue` (shows only overdue, non-done tasks)

### `update`

```bash
go run . update 2 --desc "Finish chapter 4"
go run . update 2 --status in-progress --priority high
```

Flags:

- `--desc "text"`
- `--status todo|in-progress|done`
- `--priority high|medium|low`

### `delete`

```bash
go run . delete 3
go run . delete 3 4 7
```

### `mark-in-progress`

```bash
go run . mark-in-progress 1
go run . mark-in-progress 1 2 3
```

### `mark-done`

```bash
go run . mark-done 1
go run . mark-done 1 2 3
```

### `search`

```bash
go run . search "dbms"
```

### `export`

```bash
go run . export backup.json
```

Exports current tasks to the given file (overwrites if it exists).

### `import`

```bash
go run . import backup.json
go run . import backup.json --merge
go run . import backup.json --merge --dedupe
```

Behavior:

- Default (no `--merge`): replaces existing tasks
- Replace mode creates a backup file:
  - `tasks_YYYYMMDD_HHMMSS.bak.json`
- `--merge`: appends imported tasks to existing tasks
- `--dedupe`: skips duplicates when merging (based on `description|status|priority|dueDate`)

## Data Format

Each task is stored as:

```json
{
  "id": 1,
  "description": "Study DBMS",
  "status": "todo",
  "priority": "medium",
  "dueDate": "2026-05-01",
  "createdAt": "2026-04-24T10:30:00+05:30",
  "updatedAt": "2026-04-24T10:30:00+05:30"
}
```

Rules:

- `status`: `todo | in-progress | done`
- `priority`: `high | medium | low`
- `dueDate`: empty string or `YYYY-MM-DD`
- Timestamps use RFC3339 format

## Notes

- Data is stored in `tasks.json` in the current working directory.
- IDs are generated as `max(existing ID) + 1`.
- Overdue check compares due date against today's date (done tasks are never treated as overdue).
