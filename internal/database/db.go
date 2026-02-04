package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

var (
	db          *sql.DB
	once        sync.Once
	mu          sync.RWMutex
	getDBPathFn = getDBPath // Allow overriding for tests
)

// InitDB initializes the database connection and runs migrations
func InitDB() error {
	var initErr error
	once.Do(func() {
		// Get the database path
		dbPath, err := getDBPathFn()
		if err != nil {
			initErr = fmt.Errorf("failed to get database path: %w", err)
			return
		}

		// Ensure the directory exists
		dbDir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			initErr = fmt.Errorf("failed to create database directory: %w", err)
			return
		}

		// Open database connection with WAL mode
		database, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL")
		if err != nil {
			initErr = fmt.Errorf("failed to open database: %w", err)
			return
		}

		// Test the connection
		if err := database.Ping(); err != nil {
			database.Close()
			initErr = fmt.Errorf("failed to ping database: %w", err)
			return
		}

		// Enable foreign keys
		if _, err := database.Exec("PRAGMA foreign_keys = ON"); err != nil {
			database.Close()
			initErr = fmt.Errorf("failed to enable foreign keys: %w", err)
			return
		}

		// Set connection pool settings for concurrent access
		database.SetMaxOpenConns(25)
		database.SetMaxIdleConns(5)

		mu.Lock()
		db = database
		mu.Unlock()

		// Run migrations
		if err := runMigrations(database); err != nil {
			database.Close()
			mu.Lock()
			db = nil
			mu.Unlock()
			initErr = fmt.Errorf("failed to run migrations: %w", err)
			return
		}
	})

	return initErr
}

// GetDB returns the database connection
func GetDB() (*sql.DB, error) {
	mu.RLock()
	defer mu.RUnlock()

	if db == nil {
		return nil, fmt.Errorf("database not initialized, call InitDB first")
	}

	return db, nil
}

// CloseDB closes the database connection
func CloseDB() error {
	mu.Lock()
	defer mu.Unlock()

	if db != nil {
		err := db.Close()
		db = nil
		once = sync.Once{} // Reset once so InitDB can be called again
		return err
	}

	return nil
}

// getDBPath returns the path to the database file
func getDBPath() (string, error) {
	// Get the user's home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	// Return the path to the database file at ~/.config/bcron/bcron.db
	return filepath.Join(homeDir, ".config", "bcron", "bcron.db"), nil
}
