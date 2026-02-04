package database

import (
	"github.com/mitchel/bash-cron/internal/models"
)

// DB is the interface for database operations used by the TUI
type DB interface {
	// Task operations
	CreateTask(task *models.Task) error
	GetTask(id int64) (*models.Task, error)
	GetAllTasks() ([]*models.Task, error)
	GetTasksByStatus(status string) ([]*models.Task, error)
	UpdateTask(task *models.Task) error
	DeleteTask(id int64) error

	// Execution operations
	CreateExecution(execution *models.Execution) error
	GetExecution(id int64) (*models.Execution, error)
	GetExecutionsByTaskID(taskID int64) ([]*models.Execution, error)
	UpdateExecution(execution *models.Execution) error

	// Close the database connection
	Close() error
}

// DBAdapter wraps the package-level database functions to implement the DB interface
type DBAdapter struct{}

// NewDBAdapter creates a new database adapter
// Note: InitDB() must be called before using this adapter
func NewDBAdapter() *DBAdapter {
	return &DBAdapter{}
}

// CreateTask creates a new task
func (a *DBAdapter) CreateTask(task *models.Task) error {
	return CreateTask(task)
}

// GetTask retrieves a task by ID
func (a *DBAdapter) GetTask(id int64) (*models.Task, error) {
	return GetTask(id)
}

// GetAllTasks retrieves all tasks
func (a *DBAdapter) GetAllTasks() ([]*models.Task, error) {
	return GetAllTasks()
}

// GetTasksByStatus retrieves tasks by status
func (a *DBAdapter) GetTasksByStatus(status string) ([]*models.Task, error) {
	// Use the existing GetAllTasks and filter by status
	tasks, err := GetAllTasks()
	if err != nil {
		return nil, err
	}

	var filtered []*models.Task
	for _, task := range tasks {
		if task.Status == status {
			filtered = append(filtered, task)
		}
	}
	return filtered, nil
}

// UpdateTask updates an existing task
func (a *DBAdapter) UpdateTask(task *models.Task) error {
	return UpdateTask(task)
}

// DeleteTask deletes a task by ID
func (a *DBAdapter) DeleteTask(id int64) error {
	return DeleteTask(id)
}

// CreateExecution creates a new execution record
func (a *DBAdapter) CreateExecution(execution *models.Execution) error {
	return CreateExecution(execution)
}

// GetExecution retrieves an execution by ID
func (a *DBAdapter) GetExecution(id int64) (*models.Execution, error) {
	return GetExecution(id)
}

// GetExecutionsByTaskID retrieves all executions for a task
func (a *DBAdapter) GetExecutionsByTaskID(taskID int64) ([]*models.Execution, error) {
	// The existing function has a limit parameter, we'll use 1000 for "all"
	return GetExecutionsByTaskID(taskID, 1000)
}

// UpdateExecution updates an existing execution
func (a *DBAdapter) UpdateExecution(execution *models.Execution) error {
	return UpdateExecution(execution)
}

// Close closes the database connection
func (a *DBAdapter) Close() error {
	return CloseDB()
}
