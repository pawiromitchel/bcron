package scheduler

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

const (
	// CheckInterval is how often the daemon checks for due tasks
	CheckInterval = 30 * time.Second

	// DefaultPIDFile is the default location for the PID file
	DefaultPIDFile = "~/.config/bcron/bcron.pid"
)

// Daemon represents the scheduler daemon
type Daemon struct {
	scheduler   *Scheduler
	db          *sql.DB
	pidFile     string
	checkTicker *time.Ticker
	stopChan    chan struct{}
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewDaemon creates a new daemon instance
func NewDaemon(db *sql.DB, pidFile string) *Daemon {
	if pidFile == "" {
		pidFile = DefaultPIDFile
	}

	// Expand ~ to home directory
	if pidFile[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err == nil {
			pidFile = filepath.Join(home, pidFile[2:])
		}
	}

	scheduler := NewScheduler(db)
	ctx, cancel := context.WithCancel(context.Background())
	scheduler.SetShutdownContext(ctx)

	return &Daemon{
		scheduler: scheduler,
		db:        db,
		pidFile:   pidFile,
		stopChan:  make(chan struct{}),
		ctx:       ctx,
		cancel:    cancel,
	}
}

// Start starts the daemon
func (d *Daemon) Start() error {
	log.Printf("Starting bcron scheduler daemon...")

	// Check if daemon is already running
	if d.isRunning() {
		return fmt.Errorf("daemon is already running (PID file exists: %s)", d.pidFile)
	}

	// Create PID file
	if err := d.writePIDFile(); err != nil {
		return fmt.Errorf("failed to create PID file: %w", err)
	}

	// Setup signal handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGTERM, syscall.SIGINT)

	// Create ticker for periodic checks
	d.checkTicker = time.NewTicker(CheckInterval)

	log.Printf("Daemon started, checking for tasks every %v", CheckInterval)

	// Run initial check immediately
	go d.checkTasks()

	// Main daemon loop
	for {
		select {
		case <-d.checkTicker.C:
			// Periodic check
			go d.checkTasks()

		case sig := <-sigChan:
			log.Printf("Received signal: %v", sig)
			return d.shutdown()

		case <-d.stopChan:
			log.Printf("Received stop signal")
			return d.shutdown()
		}
	}
}

// Stop signals the daemon to stop
func (d *Daemon) Stop() {
	close(d.stopChan)
}

// shutdown performs graceful shutdown
func (d *Daemon) shutdown() error {
	log.Printf("Shutting down daemon...")

	// Stop the ticker
	if d.checkTicker != nil {
		d.checkTicker.Stop()
	}

	// Cancel the context to signal all operations to stop
	d.cancel()

	// Wait for all running tasks to complete
	d.scheduler.WaitForRunningTasks()

	// Remove PID file
	if err := d.removePIDFile(); err != nil {
		log.Printf("Warning: failed to remove PID file: %v", err)
	}

	log.Printf("Daemon stopped")
	return nil
}

// checkTasks checks for and executes due tasks
func (d *Daemon) checkTasks() {
	count, err := d.scheduler.CheckAndExecuteTasks()
	if err != nil {
		log.Printf("Error checking tasks: %v", err)
		return
	}

	if count > 0 {
		log.Printf("Executed %d task(s)", count)
	}
}

// isRunning checks if the daemon is already running by checking the PID file
func (d *Daemon) isRunning() bool {
	// Check if PID file exists
	pidBytes, err := os.ReadFile(d.pidFile)
	if err != nil {
		// PID file doesn't exist or can't be read
		return false
	}

	// Parse PID
	pid, err := strconv.Atoi(string(pidBytes))
	if err != nil {
		// Invalid PID file
		return false
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		// Process doesn't exist
		return false
	}

	// Send signal 0 to check if process is alive (doesn't actually send a signal)
	err = process.Signal(syscall.Signal(0))
	if err != nil {
		// Process is not alive
		return false
	}

	// Process exists and is alive
	return true
}

// writePIDFile writes the current process ID to the PID file
func (d *Daemon) writePIDFile() error {
	// Ensure directory exists
	pidDir := filepath.Dir(d.pidFile)
	if err := os.MkdirAll(pidDir, 0755); err != nil {
		return fmt.Errorf("failed to create PID directory: %w", err)
	}

	// Write PID
	pid := os.Getpid()
	pidStr := strconv.Itoa(pid)

	if err := os.WriteFile(d.pidFile, []byte(pidStr), 0644); err != nil {
		return fmt.Errorf("failed to write PID file: %w", err)
	}

	log.Printf("PID file created: %s (PID: %d)", d.pidFile, pid)
	return nil
}

// removePIDFile removes the PID file
func (d *Daemon) removePIDFile() error {
	if err := os.Remove(d.pidFile); err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("failed to remove PID file: %w", err)
		}
	}

	log.Printf("PID file removed: %s", d.pidFile)
	return nil
}

// GetStatus returns the current status of the daemon
func (d *Daemon) GetStatus() (bool, int, int) {
	running := d.isRunning()
	runningTasks := d.scheduler.GetRunningTaskCount()

	var pid int
	if running {
		if pidBytes, err := os.ReadFile(d.pidFile); err == nil {
			pid, _ = strconv.Atoi(string(pidBytes))
		}
	}

	return running, pid, runningTasks
}
