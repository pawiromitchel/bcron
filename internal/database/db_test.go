package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mitchel/bash-cron/internal/models"
)

func TestInitDB(t *testing.T) {
	// Create a temporary directory for the test database
	tempDir := t.TempDir()
	testDBPath := filepath.Join(tempDir, "test.db")

	// Override the getDBPath function for testing
	originalGetDBPath := getDBPathFn
	getDBPathFn = func() (string, error) {
		return testDBPath, nil
	}
	defer func() { getDBPathFn = originalGetDBPath }()

	// Initialize the database
	err := InitDB()
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}

	// Verify the database file was created
	if _, err := os.Stat(testDBPath); os.IsNotExist(err) {
		t.Fatal("Database file was not created")
	}

	// Verify we can get the database connection
	db, err := GetDB()
	if err != nil {
		t.Fatalf("GetDB failed: %v", err)
	}

	// Verify the tables were created
	tables := []string{"tasks", "executions"}
	for _, table := range tables {
		var name string
		err = db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Fatalf("Table %s was not created: %v", table, err)
		}
	}

	// Clean up
	CloseDB()
}

func TestTaskCRUD(t *testing.T) {
	// Setup test database
	tempDir := t.TempDir()
	testDBPath := filepath.Join(tempDir, "test.db")
	
	originalGetDBPath := getDBPathFn
	getDBPathFn = func() (string, error) {
		return testDBPath, nil
	}
	defer func() { getDBPathFn = originalGetDBPath }()

	if err := InitDB(); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer CloseDB()

	// Create a test task
	task := &models.Task{
		Name:          "test-task",
		Command:       "echo 'hello'",
		ScheduledTime: "0 9 * * MON-FRI",
		Timezone:      "UTC",
		Status:        models.StatusActive,
	}

	// Test CreateTask
	err := CreateTask(task)
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}
	if task.ID == 0 {
		t.Fatal("Task ID was not set after creation")
	}

	// Test GetTask
	retrieved, err := GetTask(task.ID)
	if err != nil {
		t.Fatalf("GetTask failed: %v", err)
	}
	if retrieved.Name != task.Name {
		t.Errorf("Expected task name %s, got %s", task.Name, retrieved.Name)
	}

	// Test GetTaskByName
	retrieved, err = GetTaskByName(task.Name)
	if err != nil {
		t.Fatalf("GetTaskByName failed: %v", err)
	}
	if retrieved.ID != task.ID {
		t.Errorf("Expected task ID %d, got %d", task.ID, retrieved.ID)
	}

	// Test UpdateTask
	task.Command = "echo 'updated'"
	err = UpdateTask(task)
	if err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}

	retrieved, err = GetTask(task.ID)
	if err != nil {
		t.Fatalf("GetTask after update failed: %v", err)
	}
	if retrieved.Command != "echo 'updated'" {
		t.Errorf("Task was not updated. Expected command 'echo 'updated'', got %s", retrieved.Command)
	}

	// Test GetAllTasks
	tasks, err := GetAllTasks()
	if err != nil {
		t.Fatalf("GetAllTasks failed: %v", err)
	}
	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	// Test GetPendingTasks
	pending, err := GetPendingTasks()
	if err != nil {
		t.Fatalf("GetPendingTasks failed: %v", err)
	}
	if len(pending) != 1 {
		t.Errorf("Expected 1 pending task, got %d", len(pending))
	}

	// Test DeleteTask (soft delete)
	err = DeleteTask(task.ID)
	if err != nil {
		t.Fatalf("DeleteTask failed: %v", err)
	}

	// Verify task is not returned by GetTask
	_, err = GetTask(task.ID)
	if err == nil {
		t.Error("Expected error when getting deleted task, got nil")
	}

	// Verify task is not in GetAllTasks
	tasks, err = GetAllTasks()
	if err != nil {
		t.Fatalf("GetAllTasks after delete failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks after deletion, got %d", len(tasks))
	}
}

func TestExecutionCRUD(t *testing.T) {
	// Setup test database
	tempDir := t.TempDir()
	testDBPath := filepath.Join(tempDir, "test.db")
	
	originalGetDBPath := getDBPathFn
	getDBPathFn = func() (string, error) {
		return testDBPath, nil
	}
	defer func() { getDBPathFn = originalGetDBPath }()

	if err := InitDB(); err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	defer CloseDB()

	// Create a test task first
	task := &models.Task{
		Name:          "test-task",
		Command:       "echo 'hello'",
		ScheduledTime: "0 9 * * MON-FRI",
		Timezone:      "UTC",
		Status:        models.StatusActive,
	}
	if err := CreateTask(task); err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	// Create a test execution
	execution := &models.Execution{
		TaskID: task.ID,
		Status: models.ExecutionStatusRunning,
	}

	// Test CreateExecution
	err := CreateExecution(execution)
	if err != nil {
		t.Fatalf("CreateExecution failed: %v", err)
	}
	if execution.ID == 0 {
		t.Fatal("Execution ID was not set after creation")
	}

	// Test GetExecution
	retrieved, err := GetExecution(execution.ID)
	if err != nil {
		t.Fatalf("GetExecution failed: %v", err)
	}
	if retrieved.TaskID != execution.TaskID {
		t.Errorf("Expected task ID %d, got %d", execution.TaskID, retrieved.TaskID)
	}

	// Test UpdateExecution
	execution.Status = models.ExecutionStatusCompleted
	execution.ExitCode = sql.NullInt64{Int64: 0, Valid: true}
	execution.CompletedAt = sql.NullTime{Time: time.Now(), Valid: true}
	execution.Stdout = sql.NullString{String: "hello", Valid: true}

	err = UpdateExecution(execution)
	if err != nil {
		t.Fatalf("UpdateExecution failed: %v", err)
	}

	retrieved, err = GetExecution(execution.ID)
	if err != nil {
		t.Fatalf("GetExecution after update failed: %v", err)
	}
	if retrieved.Status != models.ExecutionStatusCompleted {
		t.Errorf("Execution was not updated. Expected status 'completed', got %s", retrieved.Status)
	}

	// Test GetExecutionsByTaskID
	executions, err := GetExecutionsByTaskID(task.ID, 10)
	if err != nil {
		t.Fatalf("GetExecutionsByTaskID failed: %v", err)
	}
	if len(executions) != 1 {
		t.Errorf("Expected 1 execution, got %d", len(executions))
	}

	// Test GetRecentExecutions
	recent, err := GetRecentExecutions(10)
	if err != nil {
		t.Fatalf("GetRecentExecutions failed: %v", err)
	}
	if len(recent) != 1 {
		t.Errorf("Expected 1 recent execution, got %d", len(recent))
	}
}
