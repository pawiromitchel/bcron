# Database Package

This package provides the database layer for bash-cron using SQLite3 with WAL (Write-Ahead Logging) mode for concurrent access.

## Database Location

The database is stored at: `~/.config/bcron/bcron.db`

## Schema

### Tasks Table
- `id`: Integer (Primary Key, Auto-increment)
- `name`: Text (Unique, Not Null)
- `command`: Text (Not Null)
- `scheduled_time`: Text (Cron expression, Not Null)
- `timezone`: Text (IANA timezone, Default: 'UTC')
- `status`: Text (Check constraint: 'active', 'inactive', 'deleted', Default: 'active')
- `created_at`: DateTime (Default: CURRENT_TIMESTAMP)
- `updated_at`: DateTime (Default: CURRENT_TIMESTAMP)

### Executions Table
- `id`: Integer (Primary Key, Auto-increment)
- `task_id`: Integer (Foreign Key to tasks.id, ON DELETE CASCADE)
- `started_at`: DateTime (Default: CURRENT_TIMESTAMP)
- `completed_at`: DateTime (Nullable)
- `exit_code`: Integer (Nullable)
- `stdout`: Text (Nullable)
- `stderr`: Text (Nullable)
- `status`: Text (Check constraint: 'pending', 'running', 'completed', 'failed', Default: 'pending')

### Indices
- `idx_tasks_status`: Index on tasks(status)
- `idx_tasks_name`: Index on tasks(name)
- `idx_tasks_created_at`: Index on tasks(created_at)
- `idx_executions_task_id`: Index on executions(task_id)
- `idx_executions_status`: Index on executions(status)
- `idx_executions_started_at`: Index on executions(started_at)
- `idx_executions_completed_at`: Index on executions(completed_at)

## Usage

### Initialization

```go
import "github.com/mitchel/bash-cron/internal/database"

// Initialize the database (creates tables and runs migrations)
if err := database.InitDB(); err != nil {
    log.Fatal(err)
}
defer database.CloseDB()
```

### Task Operations

```go
import (
    "github.com/mitchel/bash-cron/internal/database"
    "github.com/mitchel/bash-cron/internal/models"
)

// Create a task
task := &models.Task{
    Name:          "backup",
    Command:       "~/scripts/backup.sh",
    ScheduledTime: "0 2 * * *", // Cron expression: Run at 2 AM every day
    Timezone:      "America/New_York",
    Status:        models.StatusActive,
}
if err := database.CreateTask(task); err != nil {
    log.Fatal(err)
}

// Get a task by ID
task, err := database.GetTask(taskID)
if err != nil {
    log.Fatal(err)
}

// Get a task by name
task, err := database.GetTaskByName("backup")
if err != nil {
    log.Fatal(err)
}

// Get all non-deleted tasks
tasks, err := database.GetAllTasks()
if err != nil {
    log.Fatal(err)
}

// Get all active tasks (ready to be scheduled)
pendingTasks, err := database.GetPendingTasks()
if err != nil {
    log.Fatal(err)
}

// Update a task
task.Command = "~/scripts/new-backup.sh"
if err := database.UpdateTask(task); err != nil {
    log.Fatal(err)
}

// Delete a task (soft delete - sets status to 'deleted')
if err := database.DeleteTask(taskID); err != nil {
    log.Fatal(err)
}
```

### Execution Operations

```go
import (
    "database/sql"
    "time"
    "github.com/mitchel/bash-cron/internal/database"
    "github.com/mitchel/bash-cron/internal/models"
)

// Create an execution
execution := &models.Execution{
    TaskID: task.ID,
    Status: models.ExecutionStatusRunning,
}
if err := database.CreateExecution(execution); err != nil {
    log.Fatal(err)
}

// Get an execution by ID
execution, err := database.GetExecution(executionID)
if err != nil {
    log.Fatal(err)
}

// Get executions for a specific task (limited to most recent N)
executions, err := database.GetExecutionsByTaskID(taskID, 10)
if err != nil {
    log.Fatal(err)
}

// Get recent executions across all tasks
recentExecutions, err := database.GetRecentExecutions(10)
if err != nil {
    log.Fatal(err)
}

// Update an execution
execution.Status = models.ExecutionStatusCompleted
execution.ExitCode = sql.NullInt64{Int64: 0, Valid: true}
execution.CompletedAt = sql.NullTime{Time: time.Now(), Valid: true}
execution.Stdout = sql.NullString{String: "Backup completed successfully", Valid: true}
if err := database.UpdateExecution(execution); err != nil {
    log.Fatal(err)
}
```

## Concurrency

The database uses WAL (Write-Ahead Logging) mode for better concurrent access. The connection pool is configured with:
- Max open connections: 25
- Max idle connections: 5

This allows multiple readers and a single writer to access the database concurrently without blocking.

## Testing

Run the tests with:
```bash
go test ./internal/database -v
```
