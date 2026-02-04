# BubbleTea TUI for bash-cron

A beautiful, intuitive terminal user interface for managing scheduled bash tasks.

## Features

### Task List View
- Display all tasks with ID, Name, Command (truncated), Scheduled Time, and Status
- Color-coded status indicators:
  - **Green** = Completed
  - **Red** = Failed
  - **Yellow** = Pending
  - **Blue** = Running
  - **Gray** = Cancelled
- Filter tasks by status (all/pending/running/completed/failed)
- Keyboard navigation with vim-like keys

### Task Form
- Create new tasks or edit existing ones
- Fields:
  - Name: Task identifier
  - Command: Bash command to execute
  - Date: YYYY-MM-DD format
  - Time: HH:MM format (24-hour)
  - Timezone: IANA timezone (e.g., UTC, America/New_York)
- Real-time input validation
- Tab/Shift+Tab navigation between fields
- Visual focus indicators

### Execution History
- View all executions for a selected task
- Display: Start time, Duration, Exit code, Status
- Browse execution logs (stdout/stderr)
- Scrollable log viewer with syntax highlighting
- Color-coded logs (green=stdout, red=stderr)

### Task Details
- Full task information display
- Shows all task properties
- Formatted timestamps

## Keybindings

### Task List View
- `n` - Create new task
- `e` - Edit selected task
- `d` - Delete selected task
- `enter` - View task details
- `h` - View execution history
- `f` - Cycle through status filters
- `r` - Refresh task list
- `tab` - Switch views (future)
- `q` - Quit application
- `↑/↓` - Navigate tasks

### Task Form
- `tab` / `shift+tab` - Navigate fields
- `↑/↓` - Navigate fields
- `enter` - Confirm button action
- `esc` - Cancel and return

### Execution History
- `enter` - View logs for selected execution
- `esc` / `q` / `backspace` - Return to task list

### Log Viewer
- `↑/↓` or `j/k` - Scroll one line
- `pageup/pagedown` - Scroll one page
- `home` - Jump to top
- `esc` / `q` / `backspace` - Return to history list

## Usage Example

```go
package main

import (
    "log"

    "github.com/mitchel/bash-cron/internal/database"
    "github.com/mitchel/bash-cron/internal/tui"
)

func main() {
    // Initialize database
    if err := database.InitDB(); err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
    defer database.CloseDB()

    // Create database adapter for TUI
    db := database.NewDBAdapter()

    // Run TUI
    if err := tui.Run(db); err != nil {
        log.Fatalf("TUI error: %v", err)
    }
}
```

## Architecture

The TUI is built with:
- **BubbleTea**: Elm-inspired framework for terminal UIs
- **Bubbles**: Pre-built components (table, textinput)
- **Lipgloss**: Styling and layout

### Components

1. **tui.go**: Main application orchestrator
   - Handles view routing
   - Manages global state
   - Coordinates database operations

2. **tasks.go**: Task list view
   - Table display with filtering
   - Task selection and manipulation
   - Status-based styling

3. **form.go**: Task creation/editing
   - Text input fields
   - Validation logic
   - Save/cancel buttons

4. **history.go**: Execution history
   - Two-pane view (list + logs)
   - Scrollable log viewer
   - Execution details formatting

5. **styles.go**: Visual design system
   - Consistent color scheme
   - Reusable styles
   - Status formatters

## Database Interface

The TUI uses the `database.DB` interface for all database operations:

```go
type DB interface {
    CreateTask(task *models.Task) error
    GetTask(id int64) (*models.Task, error)
    GetAllTasks() ([]*models.Task, error)
    GetTasksByStatus(status string) ([]*models.Task, error)
    UpdateTask(task *models.Task) error
    DeleteTask(id int64) error
    CreateExecution(execution *models.Execution) error
    GetExecution(id int64) (*models.Execution, error)
    GetExecutionsByTaskID(taskID int64) ([]*models.Execution, error)
    UpdateExecution(execution *models.Execution) error
    Close() error
}
```

The `database.DBAdapter` provides an implementation that wraps the existing package-level database functions.

## Future Enhancements

- Real-time task execution updates
- Task duplication
- Bulk operations
- Search functionality
- Export/import tasks
- Execution statistics dashboard
- Task templates
- Cron expression builder
- Dark/light theme toggle
