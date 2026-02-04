package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/mitchel/bash-cron/internal/models"
)

// Task CRUD Operations

// CreateTask creates a new task in the database
func CreateTask(task *models.Task) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	now := time.Now()
	task.CreatedAt = now
	task.UpdatedAt = now

	// Set default status if not provided
	if task.Status == "" {
		task.Status = models.StatusActive
	}

	query := `
		INSERT INTO tasks (name, command, scheduled_time, timezone, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.Exec(query,
		task.Name,
		task.Command,
		task.ScheduledTime,
		task.Timezone,
		task.Status,
		task.CreatedAt,
		task.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	task.ID = id
	return nil
}

// GetTask retrieves a task by ID
func GetTask(id int64) (*models.Task, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, command, scheduled_time, timezone, status, created_at, updated_at
		FROM tasks
		WHERE id = ? AND status != 'deleted'
	`

	task := &models.Task{}
	err = db.QueryRow(query, id).Scan(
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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// GetTaskByName retrieves a task by name
func GetTaskByName(name string) (*models.Task, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, command, scheduled_time, timezone, status, created_at, updated_at
		FROM tasks
		WHERE name = ? AND status != 'deleted'
	`

	task := &models.Task{}
	err = db.QueryRow(query, name).Scan(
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
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task not found")
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// GetAllTasks retrieves all non-deleted tasks
func GetAllTasks() ([]*models.Task, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, command, scheduled_time, timezone, status, created_at, updated_at
		FROM tasks
		WHERE status != 'deleted'
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get all tasks: %w", err)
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

// GetPendingTasks retrieves all active tasks (ready to be scheduled)
func GetPendingTasks() ([]*models.Task, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, name, command, scheduled_time, timezone, status, created_at, updated_at
		FROM tasks
		WHERE status = 'active'
		ORDER BY created_at DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending tasks: %w", err)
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

// UpdateTask updates an existing task
func UpdateTask(task *models.Task) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	task.UpdatedAt = time.Now()

	query := `
		UPDATE tasks
		SET name = ?, command = ?, scheduled_time = ?, timezone = ?, status = ?, updated_at = ?
		WHERE id = ?
	`

	result, err := db.Exec(query,
		task.Name,
		task.Command,
		task.ScheduledTime,
		task.Timezone,
		task.Status,
		task.UpdatedAt,
		task.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// DeleteTask soft deletes a task by setting its status to 'deleted'
func DeleteTask(id int64) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	query := `
		UPDATE tasks
		SET status = 'deleted', updated_at = ?
		WHERE id = ?
	`

	result, err := db.Exec(query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("task not found")
	}

	return nil
}

// Execution CRUD Operations

// CreateExecution creates a new execution in the database
func CreateExecution(execution *models.Execution) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	execution.StartedAt = time.Now()

	// Set default status if not provided
	if execution.Status == "" {
		execution.Status = models.ExecutionStatusPending
	}

	query := `
		INSERT INTO executions (task_id, started_at, completed_at, exit_code, stdout, stderr, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := db.Exec(query,
		execution.TaskID,
		execution.StartedAt,
		execution.CompletedAt,
		execution.ExitCode,
		execution.Stdout,
		execution.Stderr,
		execution.Status,
	)
	if err != nil {
		return fmt.Errorf("failed to create execution: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	execution.ID = id
	return nil
}

// GetExecution retrieves an execution by ID
func GetExecution(id int64) (*models.Execution, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, task_id, started_at, completed_at, exit_code, stdout, stderr, status
		FROM executions
		WHERE id = ?
	`

	execution := &models.Execution{}
	err = db.QueryRow(query, id).Scan(
		&execution.ID,
		&execution.TaskID,
		&execution.StartedAt,
		&execution.CompletedAt,
		&execution.ExitCode,
		&execution.Stdout,
		&execution.Stderr,
		&execution.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("execution not found")
		}
		return nil, fmt.Errorf("failed to get execution: %w", err)
	}

	return execution, nil
}

// GetExecutionsByTaskID retrieves all executions for a task
func GetExecutionsByTaskID(taskID int64, limit int) ([]*models.Execution, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, task_id, started_at, completed_at, exit_code, stdout, stderr, status
		FROM executions
		WHERE task_id = ?
		ORDER BY started_at DESC
		LIMIT ?
	`

	rows, err := db.Query(query, taskID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get executions: %w", err)
	}
	defer rows.Close()

	var executions []*models.Execution
	for rows.Next() {
		execution := &models.Execution{}
		err := rows.Scan(
			&execution.ID,
			&execution.TaskID,
			&execution.StartedAt,
			&execution.CompletedAt,
			&execution.ExitCode,
			&execution.Stdout,
			&execution.Stderr,
			&execution.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan execution: %w", err)
		}
		executions = append(executions, execution)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating executions: %w", err)
	}

	return executions, nil
}

// GetRecentExecutions retrieves the most recent executions across all tasks
func GetRecentExecutions(limit int) ([]*models.Execution, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := `
		SELECT id, task_id, started_at, completed_at, exit_code, stdout, stderr, status
		FROM executions
		ORDER BY started_at DESC
		LIMIT ?
	`

	rows, err := db.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent executions: %w", err)
	}
	defer rows.Close()

	var executions []*models.Execution
	for rows.Next() {
		execution := &models.Execution{}
		err := rows.Scan(
			&execution.ID,
			&execution.TaskID,
			&execution.StartedAt,
			&execution.CompletedAt,
			&execution.ExitCode,
			&execution.Stdout,
			&execution.Stderr,
			&execution.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan execution: %w", err)
		}
		executions = append(executions, execution)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating executions: %w", err)
	}

	return executions, nil
}

// UpdateExecution updates an existing execution
func UpdateExecution(execution *models.Execution) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	query := `
		UPDATE executions
		SET completed_at = ?, exit_code = ?, stdout = ?, stderr = ?, status = ?
		WHERE id = ?
	`

	result, err := db.Exec(query,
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

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("execution not found")
	}

	return nil
}
