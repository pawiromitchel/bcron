package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mitchel/bash-cron/internal/cli"
	"github.com/mitchel/bash-cron/internal/database"
	"github.com/mitchel/bash-cron/internal/tui"
	"github.com/spf13/cobra"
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
		// If no subcommand is provided, launch the TUI
		dbAdapter := database.NewDBAdapter()
		return tui.Run(dbAdapter)
	},
}

func init() {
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
