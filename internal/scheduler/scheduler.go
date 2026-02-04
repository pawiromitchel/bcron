package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/mitchel/bash-cron/internal/models"
)

// Scheduler manages task scheduling and execution
type Scheduler struct {
	db              *sql.DB
	runningTasks    map[int64]context.CancelFunc
	runningTasksMu  sync.RWMutex
	maxConcurrent   int
	executionWg     sync.WaitGroup
	shutdownContext context.Context
}

// NewScheduler creates a new scheduler instance
func NewScheduler(db *sql.DB) *Scheduler {
	return &Scheduler{
		db:            db,
		runningTasks:  make(map[int64]context.CancelFunc),
		maxConcurrent: 10, // Allow up to 10 concurrent tasks
	}
}

// SetShutdownContext sets the context used for graceful shutdown
func (s *Scheduler) SetShutdownContext(ctx context.Context) {
	s.shutdownContext = ctx
}

// CheckAndExecuteTasks finds and executes all due tasks
// It looks for tasks that:
// - Are in pending status
// - Have a scheduled_time <= now
// Returns the number of tasks found and executed
func (s *Scheduler) CheckAndExecuteTasks() (int, error) {
	// Find all due tasks
	tasks, err := s.findDueTasks()
	if err != nil {
		return 0, fmt.Errorf("failed to find due tasks: %w", err)
	}

	if len(tasks) == 0 {
		return 0, nil
	}

	log.Printf("Found %d due task(s)", len(tasks))

	// Execute each task concurrently
	executed := 0
	for _, task := range tasks {
		// Check if we're at max concurrent tasks
		s.runningTasksMu.RLock()
		currentRunning := len(s.runningTasks)
		s.runningTasksMu.RUnlock()

		if currentRunning >= s.maxConcurrent {
			log.Printf("Max concurrent tasks (%d) reached, skipping task %d", s.maxConcurrent, task.ID)
			continue
		}

		// Launch task execution in goroutine
		s.executionWg.Add(1)
		go func(t *models.Task) {
			defer s.executionWg.Done()
			if err := s.executeTask(t); err != nil {
				log.Printf("Error executing task %d (%s): %v", t.ID, t.Name, err)
			}
		}(task)

		executed++
	}

	return executed, nil
}

// WaitForRunningTasks waits for all running tasks to complete
func (s *Scheduler) WaitForRunningTasks() {
	log.Printf("Waiting for running tasks to complete...")
	s.executionWg.Wait()
	log.Printf("All tasks completed")
}

// GetRunningTaskCount returns the number of currently running tasks
func (s *Scheduler) GetRunningTaskCount() int {
	s.runningTasksMu.RLock()
	defer s.runningTasksMu.RUnlock()
	return len(s.runningTasks)
}

// findDueTasks queries the database for tasks that are due to execute
func (s *Scheduler) findDueTasks() ([]*models.Task, error) {
	query := `
		SELECT id, name, command, scheduled_time, timezone, status, created_at, updated_at
		FROM tasks
		WHERE status = ?
		AND datetime(scheduled_time) <= datetime('now')
		ORDER BY scheduled_time ASC
	`

	rows, err := s.db.Query(query, models.StatusPending)
	if err != nil {
		return nil, fmt.Errorf("failed to query due tasks: %w", err)
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		task := &models.Task{}

		err := rows.Scan(
			&task.ID,
			&task.Name,
			&task.Command,
			&task.ScheduledTime,
			&task.Timezone,
			&task.Status,
			&task.CreatedAt,
			&task.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan task: %w", err)
		}

		tasks = append(tasks, task)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating tasks: %w", err)
	}

	return tasks, nil
}

// executeTask executes a single task
func (s *Scheduler) executeTask(task *models.Task) error {
	log.Printf("Executing task %d: %s", task.ID, task.Name)

	// Create cancellable context for this execution
	ctx, cancel := context.WithCancel(context.Background())

	// Register the running task
	s.runningTasksMu.Lock()
	s.runningTasks[task.ID] = cancel
	s.runningTasksMu.Unlock()

	// Ensure cleanup
	defer func() {
		s.runningTasksMu.Lock()
		delete(s.runningTasks, task.ID)
		s.runningTasksMu.Unlock()
		cancel()
	}()

	// Update task status to running
	if err := s.updateTaskStatus(task.ID, models.StatusRunning); err != nil {
		return fmt.Errorf("failed to update task status to running: %w", err)
	}

	// Send notification that task has started
	if err := sendNotification(task.ID, task.Name, "started"); err != nil {
		log.Printf("Warning: failed to send start notification for task %d: %v", task.ID, err)
	}

	// Create execution record
	execution := &models.Execution{
		TaskID:    task.ID,
		StartedAt: time.Now(),
		Status:    models.ExecutionStatusRunning,
	}

	executionID, err := s.createExecution(execution)
	if err != nil {
		s.updateTaskStatus(task.ID, models.StatusFailed)
		return fmt.Errorf("failed to create execution record: %w", err)
	}

	execution.ID = executionID

	// Execute the command
	result := ExecuteCommand(ctx, task.Command)

	// Update execution record with results
	execution.Stdout = sql.NullString{String: result.Stdout, Valid: true}
	execution.Stderr = sql.NullString{String: result.Stderr, Valid: true}
	now := time.Now()
	execution.CompletedAt = sql.NullTime{Time: now, Valid: true}
	execution.ExitCode = sql.NullInt64{Int64: int64(result.ExitCode), Valid: true}

	// Determine final status
	taskStatus := models.StatusCompleted
	if result.ExitCode != 0 || result.Error != nil {
		execution.Status = models.ExecutionStatusFailed
		taskStatus = models.StatusFailed
		log.Printf("Task %d (%s) failed with exit code %d", task.ID, task.Name, result.ExitCode)
		if result.Error != nil {
			log.Printf("Task %d error: %v", task.ID, result.Error)
		}

		// Send failure notification
		if err := sendNotification(task.ID, task.Name, "failed"); err != nil {
			log.Printf("Warning: failed to send failure notification for task %d: %v", task.ID, err)
		}
	} else {
		execution.Status = models.ExecutionStatusSuccess
		log.Printf("Task %d (%s) completed successfully", task.ID, task.Name)

		// Send success notification
		if err := sendNotification(task.ID, task.Name, "completed"); err != nil {
			log.Printf("Warning: failed to send success notification for task %d: %v", task.ID, err)
		}
	}

	// Update execution record
	if err := s.updateExecution(execution); err != nil {
		log.Printf("Warning: failed to update execution record: %v", err)
	}

	// Update task status to final state
	if err := s.updateTaskStatus(task.ID, taskStatus); err != nil {
		return fmt.Errorf("failed to update task status to %s: %w", taskStatus, err)
	}

	return nil
}

// updateTaskStatus updates the status of a task
func (s *Scheduler) updateTaskStatus(taskID int64, status string) error {
	query := `
		UPDATE tasks
		SET status = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ?
	`

	_, err := s.db.Exec(query, status, taskID)
	if err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	return nil
}

// createExecution creates a new execution record
func (s *Scheduler) createExecution(execution *models.Execution) (int64, error) {
	query := `
		INSERT INTO executions (task_id, started_at, status)
		VALUES (?, ?, ?)
	`

	result, err := s.db.Exec(
		query,
		execution.TaskID,
		execution.StartedAt.Format(time.RFC3339),
		execution.Status,
	)
	if err != nil {
		return 0, fmt.Errorf("failed to insert execution: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get execution ID: %w", err)
	}

	return id, nil
}

// updateExecution updates an execution record with results
func (s *Scheduler) updateExecution(execution *models.Execution) error {
	query := `
		UPDATE executions
		SET completed_at = ?, exit_code = ?, stdout = ?, stderr = ?, status = ?
		WHERE id = ?
	`

	_, err := s.db.Exec(
		query,
		execution.CompletedAt,
		execution.ExitCode,
		execution.Stdout,
		execution.Stderr,
		execution.Status,
		execution.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update execution: %w", err)
	}

	return nil
}

// CancelTask cancels a running task by its ID
func (s *Scheduler) CancelTask(taskID int64) error {
	s.runningTasksMu.RLock()
	cancel, exists := s.runningTasks[taskID]
	s.runningTasksMu.RUnlock()

	if !exists {
		return fmt.Errorf("task %d is not currently running", taskID)
	}

	// Cancel the context
	cancel()

	// Update task status
	return s.updateTaskStatus(taskID, models.StatusCancelled)
}
