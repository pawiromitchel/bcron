package main

import (
	"fmt"
	"log"
	"os"

	"github.com/mitchel/bash-cron/internal/database"
	"github.com/mitchel/bash-cron/internal/scheduler"
)

func main() {
	// Setup logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetPrefix("[bcron-scheduler] ")

	// Initialize database
	if err := database.InitDB(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Ensure database is closed on exit
	defer func() {
		if err := database.CloseDB(); err != nil {
			log.Printf("Warning: failed to close database: %v", err)
		}
	}()

	// Get database connection
	db, err := database.GetDB()
	if err != nil {
		log.Fatalf("Failed to get database connection: %v", err)
	}

	// Parse command line arguments
	pidFile := ""
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "start":
			// Optional PID file path
			if len(os.Args) > 2 {
				pidFile = os.Args[2]
			}

		case "status":
			// Show daemon status
			d := scheduler.NewDaemon(db, pidFile)
			running, pid, taskCount := d.GetStatus()

			if running {
				fmt.Printf("Daemon is running (PID: %d)\n", pid)
				fmt.Printf("Running tasks: %d\n", taskCount)
			} else {
				fmt.Println("Daemon is not running")
			}
			return

		case "help", "-h", "--help":
			printUsage()
			return

		default:
			fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", os.Args[1])
			printUsage()
			os.Exit(1)
		}
	}

	// Create and start daemon
	daemon := scheduler.NewDaemon(db, pidFile)

	log.Printf("bcron scheduler daemon starting...")

	// Start the daemon (blocks until shutdown)
	if err := daemon.Start(); err != nil {
		log.Fatalf("Daemon error: %v", err)
	}

	log.Printf("Daemon exited cleanly")
}

func printUsage() {
	fmt.Println("Usage: bcron-scheduler [command] [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  start [pidfile]  Start the scheduler daemon (default pidfile: ~/.config/bcron/bcron.pid)")
	fmt.Println("  status          Show daemon status")
	fmt.Println("  help            Show this help message")
	fmt.Println()
	fmt.Println("The daemon will:")
	fmt.Println("  - Check for due tasks every 30 seconds")
	fmt.Println("  - Execute tasks concurrently (up to 10 at once)")
	fmt.Println("  - Handle SIGTERM and SIGINT for graceful shutdown")
	fmt.Println("  - Wait for running tasks to complete on shutdown")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  bcron-scheduler start")
	fmt.Println("  bcron-scheduler start /tmp/bcron.pid")
	fmt.Println("  bcron-scheduler status")
}
