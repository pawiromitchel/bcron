package database

import (
	"database/sql"
	"fmt"
)

// runMigrations runs all database migrations
func runMigrations(db *sql.DB) error {
	migrations := []string{
		createTasksTable,
		createExecutionsTable,
		createTasksIndices,
		createExecutionsIndices,
	}

	for i, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("failed to run migration %d: %w", i+1, err)
		}
	}

	return nil
}

const createTasksTable = `
CREATE TABLE IF NOT EXISTS tasks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	command TEXT NOT NULL,
	scheduled_time TEXT NOT NULL,
	timezone TEXT NOT NULL DEFAULT 'UTC',
	status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

const createExecutionsTable = `
CREATE TABLE IF NOT EXISTS executions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id INTEGER NOT NULL,
	started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	completed_at DATETIME,
	exit_code INTEGER,
	stdout TEXT,
	stderr TEXT,
	status TEXT NOT NULL DEFAULT 'running' CHECK(status IN ('running', 'success', 'failed')),
	FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);
`

const createTasksIndices = `
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_name ON tasks(name);
CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at);
`

const createExecutionsIndices = `
CREATE INDEX IF NOT EXISTS idx_executions_task_id ON executions(task_id);
CREATE INDEX IF NOT EXISTS idx_executions_status ON executions(status);
CREATE INDEX IF NOT EXISTS idx_executions_started_at ON executions(started_at);
CREATE INDEX IF NOT EXISTS idx_executions_completed_at ON executions(completed_at);
`
