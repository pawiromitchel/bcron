package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mitchel/bash-cron/internal/cli"
	"github.com/mitchel/bash-cron/internal/database"
	"github.com/mitchel/bash-cron/internal/scheduler"
	"github.com/mitchel/bash-cron/internal/tui"
	"github.com/spf13/cobra"
)

var (
	// Hidden flag for daemon mode
	daemonMode bool
	// Optional PID file path for daemon mode
	daemonPIDFile string
)

var rootCmd = &cobra.Command{
	Use:   "bcron",
	Short: "bcron - A modern cron-like task scheduler",
	Long: `bcron is a user-friendly task scheduler that allows you to schedule and execute
bash commands at specific times.

Features:
  - Schedule tasks with natural time formats
  - View task execution history and logs
  - Beautiful terminal UI (TUI) for task management
  - Simple CLI commands for quick operations
  - SQLite-based storage for reliability

When run without any commands, bcron launches an interactive TUI.`,
	Example: `  # Launch interactive TUI
  bcron

  # Add a new task
  bcron add "echo 'Hello'" --at "2026-02-05 12:00 UTC" --name "greeting"

  # List all tasks
  bcron list

  # View task logs
  bcron logs 1

  # Start the scheduler daemon
  bcron daemon start`,
	Version: cli.Version,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check if daemon mode is enabled
		if daemonMode {
			return runDaemonMode()
		}

		// Ensure daemon is running before launching TUI
		if err := cli.EnsureDaemonRunning(); err != nil {
			// Don't fail completely, just warn
			fmt.Fprintf(os.Stderr, "Warning: Could not start daemon: %v\n", err)
			fmt.Fprintf(os.Stderr, "Tasks will not execute until daemon is started manually.\n\n")
		}

		// If no subcommand is provided, launch the TUI
		dbAdapter := database.NewDBAdapter()
		return tui.Run(dbAdapter)
	},
}

func init() {
	// Add hidden daemon mode flag
	rootCmd.Flags().BoolVar(&daemonMode, "daemon-mode", false, "Run in daemon mode (internal use)")
	rootCmd.Flags().StringVar(&daemonPIDFile, "daemon-pid-file", "", "PID file path for daemon mode (internal use)")
	rootCmd.Flags().MarkHidden("daemon-mode")
	rootCmd.Flags().MarkHidden("daemon-pid-file")

	// Add all subcommands
	rootCmd.AddCommand(cli.AddTaskCmd)
	rootCmd.AddCommand(cli.ListTasksCmd)
	rootCmd.AddCommand(cli.DeleteTaskCmd)
	rootCmd.AddCommand(cli.RunTaskCmd)
	rootCmd.AddCommand(cli.LogsCmd)
	rootCmd.AddCommand(cli.HistoryCmd)
	rootCmd.AddCommand(cli.DaemonCmd)
	rootCmd.AddCommand(cli.VersionCmd)

	// Customize help and usage templates
	rootCmd.SetHelpCommand(&cobra.Command{
		Use:    "help [command]",
		Short:  "Help about any command",
		Hidden: false,
	})

	// Set version template
	rootCmd.SetVersionTemplate(`{{with .Name}}{{printf "%s " .}}{{end}}{{printf "version %s" .Version}}
`)
}

func main() {
	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

// runDaemonMode runs the scheduler daemon
func runDaemonMode() error {
	// Setup logging for daemon mode
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetPrefix("[bcron-daemon] ")

	log.Printf("Starting bcron scheduler daemon...")

	// Get database connection
	db, err := database.GetDB()
	if err != nil {
		return fmt.Errorf("failed to get database connection: %w", err)
	}

	// Create and start daemon
	daemon := scheduler.NewDaemon(db, daemonPIDFile)

	// Start the daemon (blocks until shutdown)
	if err := daemon.Start(); err != nil {
		return fmt.Errorf("daemon error: %w", err)
	}

	log.Printf("Daemon exited cleanly")
	return nil
}
