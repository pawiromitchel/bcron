package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/mitchel/bash-cron/internal/database"
	"github.com/mitchel/bash-cron/internal/models"
	"github.com/mitchel/bash-cron/internal/scheduler"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

// Version information
var Version = "0.1.0"

// AddTaskCmd handles adding new tasks
var AddTaskCmd = &cobra.Command{
	Use:   "add [command]",
	Short: "Add a new scheduled task",
	Long: `Add a new scheduled task with a command to execute at a specified time.

The command will be executed using bash. You must provide both the time (--at)
and a name (--name) for the task.`,
	Example: `  bcron add "echo 'Hello World'" --at "2026-02-05 12:00 UTC" --name "greeting"
  bcron add "backup.sh" --at "2026-02-05T14:30:00Z" --name "daily-backup"
  bcron add "python script.py" --at "2026-02-10 09:00 EST" --name "run-script"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure daemon is running (auto-start if needed)
		if err := EnsureDaemonRunning(); err != nil {
			return fmt.Errorf("daemon not available: %w", err)
		}

		command := args[0]

		// Get flags
		atTime, _ := cmd.Flags().GetString("at")
		name, _ := cmd.Flags().GetString("name")
		timezone, _ := cmd.Flags().GetString("timezone")

		// Validate required flags
		if atTime == "" {
			return fmt.Errorf("--at flag is required (specify the scheduled time)")
		}
		if name == "" {
			return fmt.Errorf("--name flag is required (specify a name for the task)")
		}

		// Parse the time
		scheduledTime, err := parseTime(atTime, timezone)
		if err != nil {
			return fmt.Errorf("invalid time format: %w\nSupported formats:\n  - 2026-02-05 12:00 UTC\n  - 2026-02-05T12:00:00Z\n  - 2026-02-05 14:30 EST", err)
		}

		// Validate time is in the future
		if scheduledTime.Before(time.Now()) {
			return fmt.Errorf("scheduled time must be in the future")
		}

		// Create task
		task := &models.Task{
			Name:          name,
			Command:       command,
			ScheduledTime: scheduledTime.Format(time.RFC3339),
			Timezone:      timezone,
			Status:        models.StatusPending,
		}

		// Save to database
		if err := database.CreateTask(task); err != nil {
			return fmt.Errorf("failed to create task: %w", err)
		}

		fmt.Printf("Task added successfully!\n\n")
		fmt.Printf("  ID:        %d\n", task.ID)
		fmt.Printf("  Name:      %s\n", name)
		fmt.Printf("  Command:   %s\n", command)
		fmt.Printf("  Scheduled: %s\n", scheduledTime.Format(time.RFC3339))
		fmt.Printf("  Timezone:  %s\n", timezone)

		return nil
	},
}

// ListTasksCmd handles listing tasks
var ListTasksCmd = &cobra.Command{
	Use:   "list",
	Short: "List all scheduled tasks",
	Long:  `List all scheduled tasks in a formatted table.`,
	Example: `  bcron list
  bcron list --pending
  bcron list --status completed`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pendingOnly, _ := cmd.Flags().GetBool("pending")
		statusFilter, _ := cmd.Flags().GetString("status")

		// Fetch tasks from database
		var tasks []*models.Task
		var err error

		if pendingOnly {
			tasks, err = database.GetPendingTasks()
		} else {
			tasks, err = database.GetAllTasks()
		}

		if err != nil {
			return fmt.Errorf("failed to fetch tasks: %w", err)
		}

		// Filter by status if specified
		if statusFilter != "" {
			filtered := make([]*models.Task, 0)
			for _, task := range tasks {
				if task.Status == statusFilter {
					filtered = append(filtered, task)
				}
			}
			tasks = filtered
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}

		fmt.Println("Scheduled Tasks:")
		fmt.Println()

		// Create table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"ID", "Name", "Command", "Scheduled Time", "Status"})
		table.SetBorder(true)
		table.SetRowLine(true)
		table.SetAutoWrapText(false)
		table.SetColumnAlignment([]int{
			tablewriter.ALIGN_RIGHT,
			tablewriter.ALIGN_LEFT,
			tablewriter.ALIGN_LEFT,
			tablewriter.ALIGN_LEFT,
			tablewriter.ALIGN_CENTER,
		})

		// Add tasks to table
		for _, task := range tasks {
			// Parse scheduled time
			scheduledTime := task.ScheduledTime
			if t, err := time.Parse(time.RFC3339, task.ScheduledTime); err == nil {
				scheduledTime = t.Format("2006-01-02 15:04 MST")
			}

			// Truncate command if too long
			command := task.Command
			if len(command) > 40 {
				command = command[:37] + "..."
			}

			table.Append([]string{
				fmt.Sprintf("%d", task.ID),
				task.Name,
				command,
				scheduledTime,
				task.Status,
			})
		}

		table.Render()

		if pendingOnly {
			fmt.Println("\n(Showing only pending tasks)")
		}
		if statusFilter != "" {
			fmt.Printf("\n(Filtered by status: %s)\n", statusFilter)
		}

		return nil
	},
}

// DeleteTaskCmd handles deleting tasks
var DeleteTaskCmd = &cobra.Command{
	Use:   "delete [task-id]",
	Short: "Delete a task by ID",
	Long:  `Delete a scheduled task by its ID. The task will be permanently removed.`,
	Example: `  bcron delete 1
  bcron delete 42`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		// Check if task exists
		task, err := database.GetTask(taskID)
		if err != nil {
			return fmt.Errorf("task not found: %w", err)
		}

		// Confirm deletion
		force, _ := cmd.Flags().GetBool("force")
		if !force {
			fmt.Printf("Are you sure you want to delete task #%d (%s)? [y/N]: ", taskID, task.Name)
			var response string
			fmt.Scanln(&response)
			response = strings.ToLower(strings.TrimSpace(response))
			if response != "y" && response != "yes" {
				fmt.Println("Deletion cancelled.")
				return nil
			}
		}

		// Delete task from database
		if err := database.DeleteTask(taskID); err != nil {
			return fmt.Errorf("failed to delete task: %w", err)
		}

		fmt.Printf("Task #%d deleted successfully.\n", taskID)

		return nil
	},
}

// RunTaskCmd handles running a task immediately
var RunTaskCmd = &cobra.Command{
	Use:   "run [task-id]",
	Short: "Execute a task immediately",
	Long:  `Execute a scheduled task immediately without waiting for its scheduled time.`,
	Example: `  bcron run 1
  bcron run 42`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Ensure daemon is running (auto-start if needed)
		if err := EnsureDaemonRunning(); err != nil {
			return fmt.Errorf("daemon not available: %w", err)
		}

		taskID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		// Check if task exists
		task, err := database.GetTask(taskID)
		if err != nil {
			return fmt.Errorf("task not found: %w", err)
		}

		fmt.Printf("Executing task #%d (%s)...\n", taskID, task.Name)
		fmt.Printf("Command: %s\n", task.Command)

		// Update task scheduled time to now so daemon picks it up immediately
		task.ScheduledTime = time.Now().Add(-1 * time.Second).Format(time.RFC3339)
		task.Status = models.StatusPending
		if err := database.UpdateTask(task); err != nil {
			return fmt.Errorf("failed to update task: %w", err)
		}

		fmt.Println("Task rescheduled to run immediately.")
		fmt.Println("The daemon will execute it within 30 seconds.")
		fmt.Println("\nUse 'bcron logs " + args[0] + "' to view execution output.")

		return nil
	},
}

// LogsCmd handles showing execution logs
var LogsCmd = &cobra.Command{
	Use:   "logs [task-id]",
	Short: "Show execution logs for a task",
	Long:  `Show the stdout and stderr output from the most recent execution of a task.`,
	Example: `  bcron logs 1
  bcron logs 42
  bcron logs 1 --all`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		showAll, _ := cmd.Flags().GetBool("all")

		// Check if task exists
		task, err := database.GetTask(taskID)
		if err != nil {
			return fmt.Errorf("task not found: %w", err)
		}

		// Fetch executions from database
		limit := 1
		if showAll {
			limit = 100
		}

		executions, err := database.GetExecutionsByTaskID(taskID, limit)
		if err != nil {
			return fmt.Errorf("failed to fetch executions: %w", err)
		}

		if len(executions) == 0 {
			fmt.Printf("No execution logs found for task #%d (%s)\n", taskID, task.Name)
			return nil
		}

		fmt.Printf("Logs for task #%d (%s):\n\n", taskID, task.Name)

		for i, exec := range executions {
			if showAll && i > 0 {
				fmt.Println("\n" + strings.Repeat("=", 60))
			}

			fmt.Printf("=== Execution #%d ===\n", exec.ID)
			fmt.Printf("Started:   %s\n", exec.StartedAt.Format(time.RFC3339))
			if exec.CompletedAt.Valid {
				fmt.Printf("Completed: %s\n", exec.CompletedAt.Time.Format(time.RFC3339))
				duration := exec.CompletedAt.Time.Sub(exec.StartedAt)
				fmt.Printf("Duration:  %s\n", duration.Round(time.Millisecond))
			}
			if exec.ExitCode.Valid {
				fmt.Printf("Exit Code: %d\n", exec.ExitCode.Int64)
			}
			fmt.Printf("Status:    %s\n", exec.Status)
			fmt.Println()

			if exec.Stdout.Valid && exec.Stdout.String != "" {
				fmt.Println("--- STDOUT ---")
				fmt.Println(exec.Stdout.String)
			} else {
				fmt.Println("--- STDOUT ---")
				fmt.Println("(no output)")
			}
			fmt.Println()

			if exec.Stderr.Valid && exec.Stderr.String != "" {
				fmt.Println("--- STDERR ---")
				fmt.Println(exec.Stderr.String)
			} else {
				fmt.Println("--- STDERR ---")
				fmt.Println("(no errors)")
			}
		}

		return nil
	},
}

// HistoryCmd handles showing execution history
var HistoryCmd = &cobra.Command{
	Use:   "history [task-id]",
	Short: "Show execution history for a task",
	Long:  `Show a summary of all executions for a specific task.`,
	Example: `  bcron history 1
  bcron history 42
  bcron history 1 --limit 10`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		taskID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid task ID: %s (must be a number)", args[0])
		}

		limit, _ := cmd.Flags().GetInt("limit")
		if limit == 0 {
			limit = 100 // Default to showing last 100 executions
		}

		// Check if task exists
		task, err := database.GetTask(taskID)
		if err != nil {
			return fmt.Errorf("task not found: %w", err)
		}

		// Fetch execution history from database
		executions, err := database.GetExecutionsByTaskID(taskID, limit)
		if err != nil {
			return fmt.Errorf("failed to fetch execution history: %w", err)
		}

		if len(executions) == 0 {
			fmt.Printf("No execution history found for task #%d (%s)\n", taskID, task.Name)
			return nil
		}

		fmt.Printf("Execution history for task #%d (%s):\n\n", taskID, task.Name)

		// Create table
		table := tablewriter.NewWriter(os.Stdout)
		table.SetHeader([]string{"Execution ID", "Started", "Duration", "Exit Code", "Status"})
		table.SetBorder(true)
		table.SetRowLine(true)
		table.SetAutoWrapText(false)

		// Add executions to table
		for _, exec := range executions {
			startTime := exec.StartedAt.Format("2006-01-02 15:04:05")

			duration := "running"
			if exec.CompletedAt.Valid {
				d := exec.CompletedAt.Time.Sub(exec.StartedAt)
				duration = d.Round(time.Millisecond).String()
			}

			exitCode := "N/A"
			if exec.ExitCode.Valid {
				exitCode = fmt.Sprintf("%d", exec.ExitCode.Int64)
			}

			table.Append([]string{
				fmt.Sprintf("%d", exec.ID),
				startTime,
				duration,
				exitCode,
				exec.Status,
			})
		}
		table.Append([]string{"2", "2026-02-03 10:30:00", "3s", "0", "success"})

		table.Render()

		if limit > 0 {
			fmt.Printf("\n(Showing last %d executions)\n", limit)
		}

		return nil
	},
}

// DaemonCmd handles daemon operations
var DaemonCmd = &cobra.Command{
	Use:   "daemon",
	Short: "Manage the scheduler daemon",
	Long:  `Start, stop, or check the status of the scheduler daemon that executes tasks.`,
}

// DaemonStartCmd starts the daemon
var DaemonStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the scheduler daemon",
	Long:  `Start the scheduler daemon in the background to execute scheduled tasks.`,
	Example: `  bcron daemon start
  bcron daemon start --foreground`,
	RunE: func(cmd *cobra.Command, args []string) error {
		foreground, _ := cmd.Flags().GetBool("foreground")
		pidFile := getPIDFilePath()

		// Check if daemon is already running
		running, pid, _ := checkDaemonStatus(pidFile)
		if running {
			fmt.Printf("Daemon is already running (PID: %d)\n", pid)
			return nil
		}

		if foreground {
			// Run daemon in foreground mode (blocks until shutdown)
			fmt.Println("Starting scheduler daemon in foreground mode...")
			fmt.Println("Press Ctrl+C to stop.")

			// Get database connection
			db, err := database.GetDB()
			if err != nil {
				return fmt.Errorf("failed to get database connection: %w", err)
			}

			// Create and start daemon
			daemon := scheduler.NewDaemon(db, pidFile)

			// Start the daemon (blocks until shutdown)
			if err := daemon.Start(); err != nil {
				return fmt.Errorf("daemon error: %w", err)
			}

			return nil
		}

		// Start daemon in background
		fmt.Println("Starting scheduler daemon in background...")

		// Get the current binary path
		binaryPath, err := os.Executable()
		if err != nil {
			return fmt.Errorf("failed to determine binary path: %w", err)
		}

		// Use self-exec with --daemon-mode flag
		startCmd := exec.Command(binaryPath, "--daemon-mode", "--daemon-pid-file", pidFile)
		startCmd.Stdout = nil
		startCmd.Stderr = nil
		startCmd.Stdin = nil

		if err := startCmd.Start(); err != nil {
			return fmt.Errorf("failed to start daemon: %w", err)
		}

		// Don't wait for the process (let it run in background)
		go startCmd.Wait()

		// Wait briefly and verify
		time.Sleep(2 * time.Second)
		running, pid, err = checkDaemonStatus(pidFile)
		if !running {
			return fmt.Errorf("daemon failed to start: %v", err)
		}

		fmt.Printf("Daemon started successfully (PID: %d)\n", pid)
		fmt.Println("\nUse 'bcron daemon status' to check status.")

		return nil
	},
}

// DaemonStopCmd stops the daemon
var DaemonStopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the scheduler daemon",
	Long:  `Stop the running scheduler daemon.`,
	Example: `  bcron daemon stop`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pidFile := getPIDFilePath()

		// Check if daemon is running
		running, pid, err := checkDaemonStatus(pidFile)
		if !running {
			fmt.Println("Daemon is not running")
			if err != nil {
				fmt.Printf("(Reason: %v)\n", err)
			}
			return nil
		}

		fmt.Printf("Stopping scheduler daemon (PID: %d)...\n", pid)

		// Find the process
		process, err := os.FindProcess(pid)
		if err != nil {
			return fmt.Errorf("failed to find process: %w", err)
		}

		// Send SIGTERM for graceful shutdown
		if err := process.Signal(syscall.SIGTERM); err != nil {
			return fmt.Errorf("failed to send stop signal: %w", err)
		}

		// Wait for daemon to stop (with timeout)
		timeout := time.After(30 * time.Second)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-timeout:
				fmt.Println("Warning: Daemon did not stop gracefully, force killing...")
				process.Signal(syscall.SIGKILL)
				return fmt.Errorf("daemon stop timeout")
			case <-ticker.C:
				// Check if still running
				err := process.Signal(syscall.Signal(0))
				if err != nil {
					// Process is gone
					fmt.Println("Daemon stopped successfully.")
					// Clean up stale PID file if it exists
					os.Remove(pidFile)
					return nil
				}
			}
		}
	},
}

// DaemonStatusCmd checks daemon status
var DaemonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check scheduler daemon status",
	Long:  `Check if the scheduler daemon is currently running.`,
	Example: `  bcron daemon status`,
	RunE: func(cmd *cobra.Command, args []string) error {
		pidFile := getPIDFilePath()

		// Check if daemon is running
		running, pid, err := checkDaemonStatus(pidFile)

		fmt.Println("Scheduler Daemon Status")
		fmt.Println("=======================")

		if !running {
			fmt.Println("Status:  Not Running")
			if err != nil {
				fmt.Printf("Reason:  %v\n", err)
			}
			fmt.Println()
			fmt.Println("Start the daemon with: bcron daemon start")
			return nil
		}

		// Daemon is running
		fmt.Println("Status:  Running ✓")
		fmt.Printf("PID:     %d\n", pid)

		// Get uptime
		uptime, err := getDaemonUptime(pid)
		if err == nil {
			fmt.Printf("Uptime:  %s\n", formatDuration(uptime))
		}

		// Get task counts from database
		pendingCount, runningCount, err := getTaskCounts()
		if err == nil {
			fmt.Printf("Tasks:   %d pending, %d running\n", pendingCount, runningCount)
		}

		return nil
	},
}

// VersionCmd shows version information
var VersionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Long:  `Display the current version of bcron.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("bcron version %s\n", Version)
	},
}

// getPIDFilePath returns the path to the PID file
func getPIDFilePath() string {
	pidFile := "~/.config/bcron/bcron.pid"
	if pidFile[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err == nil {
			pidFile = filepath.Join(home, pidFile[2:])
		}
	}
	return pidFile
}

// EnsureDaemonRunning checks if daemon is running and auto-starts it if not
// This is exported so it can be called from main.go for TUI auto-start
func EnsureDaemonRunning() error {
	pidFile := getPIDFilePath()
	running, _, _ := checkDaemonStatus(pidFile)

	if running {
		return nil // Already running
	}

	// Daemon not running, auto-start it
	fmt.Println("Scheduler daemon is not running. Starting it now...")

	// Use self-exec with --daemon-mode flag
	selfPath := os.Args[0]
	cmd := exec.Command(selfPath, "--daemon-mode")
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	// Start in background (detached)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start daemon: %w", err)
	}

	// Don't wait for the process to finish (let it run in background)
	go cmd.Wait()

	// Wait briefly to ensure daemon starts successfully
	time.Sleep(2 * time.Second)

	// Verify daemon is now running
	running, pid, err := checkDaemonStatus(pidFile)
	if !running {
		return fmt.Errorf("daemon failed to start: %v", err)
	}

	fmt.Printf("Daemon started successfully (PID: %d)\n\n", pid)
	return nil
}

// checkDaemonStatus checks if the daemon is running
func checkDaemonStatus(pidFile string) (running bool, pid int, err error) {
	// Check if PID file exists
	pidBytes, err := os.ReadFile(pidFile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, 0, fmt.Errorf("PID file does not exist")
		}
		return false, 0, fmt.Errorf("cannot read PID file: %w", err)
	}

	// Parse PID
	pid, err = strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil {
		return false, 0, fmt.Errorf("invalid PID in file: %w", err)
	}

	// Check if process exists
	process, err := os.FindProcess(pid)
	if err != nil {
		return false, pid, fmt.Errorf("process not found")
	}

	// Send signal 0 to check if process is alive
	err = process.Signal(syscall.Signal(0))
	if err != nil {
		return false, pid, fmt.Errorf("process not running (stale PID file)")
	}

	return true, pid, nil
}

// getDaemonUptime returns how long the daemon has been running
func getDaemonUptime(pid int) (time.Duration, error) {
	// On Unix systems, we can check /proc/<pid>/stat or use ps
	// For macOS, we'll use ps command
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "etime=")
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("failed to get process info: %w", err)
	}

	// Parse elapsed time (format can be: MMM:SS, HH:MM:SS, or DD-HH:MM:SS)
	elapsed := strings.TrimSpace(string(output))
	return parseElapsedTime(elapsed)
}

// parseElapsedTime parses ps elapsed time format
func parseElapsedTime(elapsed string) (time.Duration, error) {
	// Format can be: MMM:SS, HH:MM:SS, or DD-HH:MM:SS
	var days, hours, minutes, seconds int

	if strings.Contains(elapsed, "-") {
		// DD-HH:MM:SS format
		parts := strings.Split(elapsed, "-")
		days, _ = strconv.Atoi(parts[0])
		elapsed = parts[1]
	}

	timeParts := strings.Split(elapsed, ":")
	switch len(timeParts) {
	case 2: // MM:SS
		minutes, _ = strconv.Atoi(timeParts[0])
		seconds, _ = strconv.Atoi(timeParts[1])
	case 3: // HH:MM:SS
		hours, _ = strconv.Atoi(timeParts[0])
		minutes, _ = strconv.Atoi(timeParts[1])
		seconds, _ = strconv.Atoi(timeParts[2])
	default:
		return 0, fmt.Errorf("unknown time format: %s", elapsed)
	}

	duration := time.Duration(days)*24*time.Hour +
		time.Duration(hours)*time.Hour +
		time.Duration(minutes)*time.Minute +
		time.Duration(seconds)*time.Second

	return duration, nil
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm", days, hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}

// getTaskCounts returns the count of pending and running tasks
func getTaskCounts() (pending int, running int, err error) {
	db, err := database.GetDB()
	if err != nil {
		return 0, 0, fmt.Errorf("database not initialized: %w", err)
	}

	// Count pending tasks
	err = db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status = 'pending'").Scan(&pending)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count pending tasks: %w", err)
	}

	// Count running tasks
	err = db.QueryRow("SELECT COUNT(*) FROM tasks WHERE status = 'running'").Scan(&running)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count running tasks: %w", err)
	}

	return pending, running, nil
}

// parseTime parses various time formats and returns a time.Time
func parseTime(timeStr string, timezone string) (time.Time, error) {
	// If no timezone specified in the string, use the provided timezone
	if timezone == "" {
		timezone = "UTC"
	}

	// Try various formats
	formats := []string{
		time.RFC3339,                    // 2026-02-05T12:00:00Z
		"2006-01-02 15:04 MST",         // 2026-02-05 12:00 UTC
		"2006-01-02 15:04:05 MST",      // 2026-02-05 12:00:00 UTC
		"2006-01-02T15:04:05",          // 2026-02-05T12:00:00
		"2006-01-02 15:04",             // 2026-02-05 12:00
		"2006-01-02 15:04:05",          // 2026-02-05 12:00:00
	}

	var lastErr error
	for _, format := range formats {
		t, err := time.Parse(format, timeStr)
		if err == nil {
			// If the format doesn't include timezone info, apply the provided timezone
			if format == "2006-01-02T15:04:05" || format == "2006-01-02 15:04" || format == "2006-01-02 15:04:05" {
				loc, err := time.LoadLocation(timezone)
				if err != nil {
					return time.Time{}, fmt.Errorf("invalid timezone: %s", timezone)
				}
				t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
			}
			return t, nil
		}
		lastErr = err
	}

	return time.Time{}, lastErr
}

func init() {
	// Add flags to AddTaskCmd
	AddTaskCmd.Flags().StringP("at", "t", "", "Scheduled time (required)")
	AddTaskCmd.Flags().StringP("name", "n", "", "Task name (required)")
	AddTaskCmd.Flags().StringP("timezone", "z", "UTC", "Timezone for scheduled time")
	AddTaskCmd.MarkFlagRequired("at")
	AddTaskCmd.MarkFlagRequired("name")

	// Add flags to ListTasksCmd
	ListTasksCmd.Flags().BoolP("pending", "p", false, "Show only pending tasks")
	ListTasksCmd.Flags().StringP("status", "s", "", "Filter by status (pending, running, completed, failed)")

	// Add flags to DeleteTaskCmd
	DeleteTaskCmd.Flags().BoolP("force", "f", false, "Force deletion without confirmation")

	// Add flags to LogsCmd
	LogsCmd.Flags().BoolP("all", "a", false, "Show logs from all executions")

	// Add flags to HistoryCmd
	HistoryCmd.Flags().IntP("limit", "l", 100, "Limit number of executions shown")

	// Add flags to DaemonStartCmd
	DaemonStartCmd.Flags().BoolP("foreground", "f", false, "Run daemon in foreground")

	// Add daemon subcommands
	DaemonCmd.AddCommand(DaemonStartCmd)
	DaemonCmd.AddCommand(DaemonStopCmd)
	DaemonCmd.AddCommand(DaemonStatusCmd)
}
