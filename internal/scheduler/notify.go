package scheduler

import (
	"fmt"
	"os/exec"
	"runtime"
)

// sendNotification sends a desktop notification
// Currently supports macOS only
func sendNotification(taskID int64, taskName string, status string) error {
	// Only support macOS for now
	if runtime.GOOS != "darwin" {
		return nil // Silently skip on non-macOS systems
	}

	// Build notification message
	var message string
	var title string

	switch status {
	case "completed":
		message = fmt.Sprintf("Task #%d - %s executed successfully", taskID, taskName)
		title = "bcron - Task Completed ✓"
	case "failed":
		message = fmt.Sprintf("Task #%d - %s failed to execute", taskID, taskName)
		title = "bcron - Task Failed ✗"
	case "started":
		message = fmt.Sprintf("Task #%d - %s started", taskID, taskName)
		title = "bcron - Task Started"
	default:
		message = fmt.Sprintf("Task #%d - %s: %s", taskID, taskName, status)
		title = "bcron Notification"
	}

	// Use osascript to send macOS notification
	script := fmt.Sprintf(`display notification "%s" with title "%s"`, message, title)
	cmd := exec.Command("osascript", "-e", script)

	// Run command (ignore errors to avoid breaking task execution)
	if err := cmd.Run(); err != nil {
		// Log but don't fail the task
		return fmt.Errorf("failed to send notification: %w", err)
	}

	return nil
}
