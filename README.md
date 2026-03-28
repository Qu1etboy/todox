# htmx-todo

A minimal todo app built with Go + Fiber + HTMX. No JavaScript frameworks, no database — just server-rendered HTML with in-memory storage.

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Language | Go 1.23 |
| Web framework | [Fiber v2](https://github.com/gofiber/fiber) |
| Frontend | [HTMX 2.0](https://htmx.org) |
| Styling | [Tailwind CSS](https://tailwindcss.com) (Play CDN) |
| Templates | Go `html/template` via gofiber/template |
| Storage | In-memory (no database) |
| Testing | [Testify](https://github.com/stretchr/testify) + Suite |

## Features

- Create, edit, and delete todos
- Toggle done/undone with a single click
- Inline editing — no page reloads
- Minimal black & white UI (Gumroad-inspired)

## Getting Started

### Prerequisites

- Go 1.23+

### Run

```bash
make run
# → http://localhost:3000
```

### Run tests

```bash
make test
```

### Build binary

```bash
make build
# → ./bin/todo-app
```

## Project Structure

```
.
├── main.go                      # Entry point: DI wiring, routes, server
├── Makefile
│
├── model/
│   └── todo.go                  # Todo struct
│
├── repository/
│   └── todo_repository.go       # TodoRepository interface + in-memory impl
│
├── service/
│   └── todo_service.go          # Business logic, validation, error types
│
├── handler/
│   └── todo_handler.go          # HTTP handlers → render HTML partials
│
└── view/
    ├── index.html               # Full page (layout + CDN scripts)
    └── partials/
        ├── todo_form.html       # Create form
        ├── todo_list.html       # Range over todos
        └── todo_item.html       # Single item: view mode + edit mode
```

### Layer responsibilities

```
Request → Handler → Service → Repository
                ↓
         Renders HTML partial
```

- **Handler** — parses request, calls service, renders the right partial
- **Service** — validates input, owns business logic, returns domain errors
- **Repository** — thread-safe in-memory CRUD; swap this for Postgres without touching anything else

## API Routes

| Method | Path | Returns | Description |
|--------|------|---------|-------------|
| `GET` | `/` | Full page | Initial load with all todos |
| `POST` | `/todos` | `partials/todo_list` | Create todo, re-render list |
| `GET` | `/todos/:id` | `partials/todo_item` (view) | Cancel edit, return to view mode |
| `GET` | `/todos/:id/edit` | `partials/todo_item` (edit) | Swap item into inline edit form |
| `PUT` | `/todos/:id` | `partials/todo_item` (view) | Save edit, return updated item |
| `PATCH` | `/todos/:id/toggle` | `partials/todo_item` (view) | Toggle done/undone |
| `DELETE` | `/todos/:id` | `200 OK` (empty) | Delete item — HTMX removes it from DOM |

### HTMX swap strategy

Every item-level response uses `hx-swap="outerHTML"` targeting `#todo-{id}`. This means each `<div id="todo-N">` is a self-contained, independently replaceable unit.

Create uses `hx-swap="innerHTML"` on `#todo-list` to replace the full list (preserves order).

## Seed Data

The in-memory repository starts with three todos so the app is useful on first load:

1. Read the HTMX documentation ✓
2. Build a todo app with Go + Fiber
3. Ship something this week

## Extending

### Swap in a real database

1. Implement `TodoRepository` interface in a new file (e.g. `repository/postgres_repository.go`)
2. Replace `repository.NewInMemoryTodoRepository()` in `main.go` with your new constructor
3. Nothing else changes

### Add a new field

1. Add the field to `model.Todo`
2. Update the service methods that set it
3. Update the HTML templates to display/edit it
