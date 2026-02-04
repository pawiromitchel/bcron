package models

import (
	"time"
)

// Task status constants
const (
	StatusActive    = "active"
	StatusInactive  = "inactive"
	StatusDeleted   = "deleted"
	StatusPending   = "pending"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
)

// Task represents a scheduled bash command
type Task struct {
	ID            int64     `json:"id" db:"id"`
	Name          string    `json:"name" db:"name"`
	Command       string    `json:"command" db:"command"`
	ScheduledTime string    `json:"scheduled_time" db:"scheduled_time"` // Cron expression (e.g., "0 9 * * MON-FRI")
	Timezone      string    `json:"timezone" db:"timezone"`              // IANA timezone (e.g., "America/New_York")
	Status        string    `json:"status" db:"status"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// IsValid checks if the task has all required fields
func (t *Task) IsValid() bool {
	return t.Name != "" && t.Command != "" && t.Timezone != ""
}

// IsPending returns true if the task is in pending status
func (t *Task) IsPending() bool {
	return t.Status == StatusPending
}

// IsRunning returns true if the task is in running status
func (t *Task) IsRunning() bool {
	return t.Status == StatusRunning
}

// IsCompleted returns true if the task is in completed status
func (t *Task) IsCompleted() bool {
	return t.Status == StatusCompleted
}

// IsFailed returns true if the task is in failed status
func (t *Task) IsFailed() bool {
	return t.Status == StatusFailed
}

// IsCancelled returns true if the task is in cancelled status
func (t *Task) IsCancelled() bool {
	return t.Status == StatusCancelled
}

// IsFinished returns true if the task is in a terminal state
func (t *Task) IsFinished() bool {
	return t.IsCompleted() || t.IsFailed() || t.IsCancelled()
}

// IsActive returns true if the task is in active status
func (t *Task) IsActive() bool {
	return t.Status == StatusActive
}

// IsInactive returns true if the task is in inactive status
func (t *Task) IsInactive() bool {
	return t.Status == StatusInactive
}

// IsDeleted returns true if the task is in deleted status
func (t *Task) IsDeleted() bool {
	return t.Status == StatusDeleted
}

// MarkAsRunning updates the task status to running
func (t *Task) MarkAsRunning() {
	t.Status = StatusRunning
	t.UpdatedAt = time.Now()
}

// MarkAsCompleted updates the task status to completed
func (t *Task) MarkAsCompleted() {
	t.Status = StatusCompleted
	t.UpdatedAt = time.Now()
}

// MarkAsFailed updates the task status to failed
func (t *Task) MarkAsFailed() {
	t.Status = StatusFailed
	t.UpdatedAt = time.Now()
}

// MarkAsCancelled updates the task status to cancelled
func (t *Task) MarkAsCancelled() {
	t.Status = StatusCancelled
	t.UpdatedAt = time.Now()
}

// GetScheduledTimeInZone returns the next scheduled time in the task's timezone
// For now, this is a placeholder that parses the ScheduledTime string as RFC3339
// In the future, this should parse cron expressions
func (t *Task) GetScheduledTimeInZone() (time.Time, error) {
	loc, err := time.LoadLocation(t.Timezone)
	if err != nil {
		return time.Time{}, err
	}

	// Try to parse as RFC3339 first
	scheduledTime, err := time.Parse(time.RFC3339, t.ScheduledTime)
	if err != nil {
		// Try other formats
		scheduledTime, err = time.Parse("2006-01-02 15:04:05", t.ScheduledTime)
		if err != nil {
			return time.Time{}, err
		}
	}

	return scheduledTime.In(loc), nil
}
