package scheduler

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ExecutionResult contains the result of a command execution
type ExecutionResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Duration time.Duration
	Error    error
}

// ExecuteCommand executes a command or script with a timeout context
// It supports:
// - Shell commands (e.g., "echo hello")
// - Script files (e.g., "./script.sh" or "/path/to/script.py")
// The default timeout is 1 hour if no context deadline is set
func ExecuteCommand(ctx context.Context, command string) *ExecutionResult {
	startTime := time.Now()
	result := &ExecutionResult{}

	// Set default timeout of 1 hour if no deadline is set
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Hour)
		defer cancel()
	}

	// Check if the command is a script file
	if isScriptFile(command) {
		result = executeScriptFile(ctx, command)
	} else {
		result = executeShellCommand(ctx, command)
	}

	result.Duration = time.Since(startTime)
	return result
}

// isScriptFile checks if the command is a path to a script file
func isScriptFile(command string) bool {
	command = strings.TrimSpace(command)

	// Check if it starts with ./ or / (absolute/relative path)
	if strings.HasPrefix(command, "./") || strings.HasPrefix(command, "/") {
		return true
	}

	// Check if it starts with ~/ (home directory)
	if strings.HasPrefix(command, "~/") {
		return true
	}

	// Check if the first token is a valid file path
	parts := strings.Fields(command)
	if len(parts) > 0 {
		firstPart := parts[0]
		if info, err := os.Stat(firstPart); err == nil && !info.IsDir() {
			return true
		}
	}

	return false
}

// executeShellCommand executes a command using sh -c
func executeShellCommand(ctx context.Context, command string) *ExecutionResult {
	result := &ExecutionResult{}

	var stdout, stderr bytes.Buffer

	// Use sh -c to execute the command
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	if err != nil {
		result.Error = err

		// Check if the error is a context cancellation (timeout)
		if ctx.Err() != nil {
			result.ExitCode = -1
			result.Error = fmt.Errorf("command timed out: %w", ctx.Err())
			return result
		}

		// Extract exit code from error
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}

		return result
	}

	result.ExitCode = 0
	return result
}

// executeScriptFile executes a script file with the appropriate interpreter
func executeScriptFile(ctx context.Context, command string) *ExecutionResult {
	result := &ExecutionResult{}

	// Parse the command to get the script path and arguments
	parts := strings.Fields(command)
	if len(parts) == 0 {
		result.Error = fmt.Errorf("empty command")
		result.ExitCode = -1
		return result
	}

	scriptPath := parts[0]
	args := parts[1:]

	// Expand ~ to home directory
	if strings.HasPrefix(scriptPath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			result.Error = fmt.Errorf("failed to get home directory: %w", err)
			result.ExitCode = -1
			return result
		}
		scriptPath = filepath.Join(home, scriptPath[2:])
	}

	// Check if the file exists
	info, err := os.Stat(scriptPath)
	if err != nil {
		result.Error = fmt.Errorf("script file not found: %w", err)
		result.ExitCode = -1
		return result
	}

	if info.IsDir() {
		result.Error = fmt.Errorf("path is a directory, not a file: %s", scriptPath)
		result.ExitCode = -1
		return result
	}

	// Detect interpreter from file extension or shebang
	interpreter, interpreterArgs := detectInterpreter(scriptPath)

	var stdout, stderr bytes.Buffer
	var cmd *exec.Cmd

	if interpreter != "" {
		// Use detected interpreter
		cmdArgs := append(interpreterArgs, scriptPath)
		cmdArgs = append(cmdArgs, args...)
		cmd = exec.CommandContext(ctx, interpreter, cmdArgs...)
	} else {
		// Try to execute directly (requires executable permission)
		cmd = exec.CommandContext(ctx, scriptPath, args...)
	}

	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()

	result.Stdout = stdout.String()
	result.Stderr = stderr.String()

	if err != nil {
		result.Error = err

		// Check if the error is a context cancellation (timeout)
		if ctx.Err() != nil {
			result.ExitCode = -1
			result.Error = fmt.Errorf("script timed out: %w", ctx.Err())
			return result
		}

		// Extract exit code from error
		if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = -1
		}

		return result
	}

	result.ExitCode = 0
	return result
}

// detectInterpreter tries to detect the appropriate interpreter for a script file
// It checks the file extension and shebang line
func detectInterpreter(scriptPath string) (string, []string) {
	// Check file extension
	ext := strings.ToLower(filepath.Ext(scriptPath))
	switch ext {
	case ".sh", ".bash":
		return "bash", []string{}
	case ".py":
		return "python3", []string{}
	case ".rb":
		return "ruby", []string{}
	case ".pl":
		return "perl", []string{}
	case ".js":
		return "node", []string{}
	case ".php":
		return "php", []string{}
	}

	// Try to read shebang line
	file, err := os.Open(scriptPath)
	if err != nil {
		return "", nil
	}
	defer file.Close()

	// Read first line
	buf := make([]byte, 256)
	n, err := file.Read(buf)
	if err != nil || n < 2 {
		return "", nil
	}

	firstLine := string(buf[:n])
	if strings.HasPrefix(firstLine, "#!") {
		// Extract shebang
		shebang := strings.Split(firstLine, "\n")[0]
		shebang = strings.TrimSpace(strings.TrimPrefix(shebang, "#!"))

		// Parse shebang (e.g., "#!/usr/bin/env python3" or "#!/bin/bash")
		parts := strings.Fields(shebang)
		if len(parts) == 0 {
			return "", nil
		}

		// Handle "env" shebangs like "#!/usr/bin/env python3"
		if strings.HasSuffix(parts[0], "/env") && len(parts) > 1 {
			return parts[1], parts[2:]
		}

		// Handle direct shebangs like "#!/bin/bash"
		return parts[0], parts[1:]
	}

	return "", nil
}
