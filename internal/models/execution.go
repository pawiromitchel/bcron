package models

import (
	"database/sql"
	"time"
)

// Execution status constants
const (
	ExecutionStatusPending   = "pending"
	ExecutionStatusRunning   = "running"
	ExecutionStatusCompleted = "completed"
	ExecutionStatusFailed    = "failed"
	ExecutionStatusSuccess   = "success"
)

// Execution represents a single execution of a task
type Execution struct {
	ID          int64          `json:"id" db:"id"`
	TaskID      int64          `json:"task_id" db:"task_id"`
	StartedAt   time.Time      `json:"started_at" db:"started_at"`
	CompletedAt sql.NullTime   `json:"completed_at,omitempty" db:"completed_at"`
	ExitCode    sql.NullInt64  `json:"exit_code,omitempty" db:"exit_code"`
	Stdout      sql.NullString `json:"stdout" db:"stdout"`
	Stderr      sql.NullString `json:"stderr" db:"stderr"`
	Status      string         `json:"status" db:"status"`
}

// IsRunning returns true if the execution is still running
func (e *Execution) IsRunning() bool {
	return e.Status == ExecutionStatusRunning
}

// IsSuccess returns true if the execution completed successfully
func (e *Execution) IsSuccess() bool {
	return e.Status == ExecutionStatusSuccess
}

// IsFailed returns true if the execution failed
func (e *Execution) IsFailed() bool {
	return e.Status == ExecutionStatusFailed
}

// IsFinished returns true if the execution is in a terminal state
func (e *Execution) IsFinished() bool {
	return e.IsSuccess() || e.IsFailed()
}

// IsPending returns true if the execution is pending
func (e *Execution) IsPending() bool {
	return e.Status == ExecutionStatusPending
}

// IsCompleted returns true if the execution completed successfully
func (e *Execution) IsCompleted() bool {
	return e.Status == ExecutionStatusCompleted
}

// Duration returns the duration of the execution
// Returns 0 if the execution hasn't completed yet
func (e *Execution) Duration() time.Duration {
	if !e.CompletedAt.Valid {
		return 0
	}
	return e.CompletedAt.Time.Sub(e.StartedAt)
}

// MarkAsSuccess marks the execution as successfully completed
func (e *Execution) MarkAsSuccess(exitCode int) {
	now := time.Now()
	e.CompletedAt = sql.NullTime{Time: now, Valid: true}
	e.ExitCode = sql.NullInt64{Int64: int64(exitCode), Valid: true}
	e.Status = ExecutionStatusSuccess
}

// MarkAsCompleted marks the execution as completed
func (e *Execution) MarkAsCompleted(exitCode int) {
	now := time.Now()
	e.CompletedAt = sql.NullTime{Time: now, Valid: true}
	e.ExitCode = sql.NullInt64{Int64: int64(exitCode), Valid: true}
	e.Status = ExecutionStatusCompleted
}

// MarkAsFailed marks the execution as failed
func (e *Execution) MarkAsFailed(exitCode int) {
	now := time.Now()
	e.CompletedAt = sql.NullTime{Time: now, Valid: true}
	e.ExitCode = sql.NullInt64{Int64: int64(exitCode), Valid: true}
	e.Status = ExecutionStatusFailed
}

// HasOutput returns true if the execution has any stdout or stderr
func (e *Execution) HasOutput() bool {
	return e.Stdout.Valid || e.Stderr.Valid
}

// HasError returns true if the execution has stderr output
func (e *Execution) HasError() bool {
	return e.Stderr.Valid && e.Stderr.String != ""
}
