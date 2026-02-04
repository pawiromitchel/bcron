# bcron - Command Scheduler Project Documentation

**Created:** 2026-02-04
**Last Updated:** 2026-02-04
**Status:** Production Ready ✅

---

## Project Overview

bcron is a modern, production-ready command scheduler built in Go featuring:
- **Interactive TUI** with split-pane view and live details panel
- **Background daemon** for reliable task execution
- **Full CLI** for command-line operations
- **SQLite database** with WAL mode for data persistence
- **Script support** for .sh, .py, .rb, .pl, .js, .php files
- **Concurrent execution** (up to 10 tasks simultaneously)
- **Real-time daemon monitoring** with accurate status reporting
- **Protected scheduling** - prevents task creation without running daemon

---

## Quick Start

```bash
# Build binaries
./build.sh

# Start the daemon
./bin/bcron-scheduler start

# Verify daemon is running
./bin/bcron daemon status

# Launch interactive TUI
./bin/bcron

# Or use CLI commands
./bin/bcron add "echo 'Hello'" --at "2026-02-05 12:00 UTC" --name "greeting"
./bin/bcron list
./bin/bcron logs 1
```

---

## Architecture

### Tech Stack
- **Language:** Go 1.x
- **Database:** SQLite with WAL mode
- **TUI Framework:** BubbleTea, Bubbles, Lipgloss
- **CLI Framework:** Cobra
- **Table Output:** tablewriter

### Project Structure
```
bash-cron/
├── cmd/
│   ├── bcron/              # Main CLI + TUI executable
│   │   └── main.go         # Entry point, initializes DB, launches TUI
│   └── scheduler/          # Background daemon
│       └── main.go         # Daemon process with graceful shutdown
│
├── internal/
│   ├── database/           # SQLite layer
│   │   ├── db.go          # Connection & initialization with WAL mode
│   │   ├── migrations.go  # Schema creation with indices
│   │   ├── queries.go     # CRUD operations for tasks and executions
│   │   └── adapter.go     # TUI adapter interface
│   │
│   ├── models/            # Data models
│   │   ├── task.go        # Task struct + timezone helpers
│   │   └── execution.go   # Execution struct + duration helpers
│   │
│   ├── scheduler/         # Daemon logic
│   │   ├── executor.go    # Command/script execution with shebang parsing
│   │   ├── scheduler.go   # Task polling (30s interval) & execution
│   │   └── daemon.go      # Process management with PID file
│   │
│   ├── tui/              # Terminal UI (fully functional)
│   │   ├── tui.go        # Main app with view routing
│   │   ├── tasks.go      # Task list with split-pane details panel
│   │   ├── form.go       # Task creation/editing form
│   │   ├── history.go    # Execution history with log viewer
│   │   └── styles.go     # Consistent UI styling
│   │
│   └── cli/              # CLI commands
│       └── commands.go    # All commands with daemon status checks
│
├── examples/
│   ├── test_tui.sh       # Comprehensive TUI test script
│   └── README.md         # Test script documentation
│
├── bin/                  # Compiled binaries
│   ├── bcron            # CLI/TUI (11MB)
│   └── bcron-scheduler  # Daemon (6.3MB)
│
└── ~/.config/bcron/      # Runtime data
    ├── bcron.db         # SQLite database
    ├── bcron.db-wal     # WAL file
    └── bcron.pid        # Daemon PID file
```

---

## Features

### 1. Interactive TUI ✨

**Split-Pane View:**
- Top: Task list table with filtering
- Bottom: Live details panel for selected task
- Automatic updates as you navigate

**Task List View:**
- Table with ID, Name, Command (truncated), Scheduled Time, Status
- Filter by status: all → pending → running → completed → failed
- Visual status indicators with color coding
- Details panel shows full command with text wrapping

**Task Form:**
- Clean, aligned input fields with visual states
- Three states: normal (gray), focused (purple), error (red)
- Inline validation with error highlighting
- Enter key advances through fields
- Tab/Shift+Tab for navigation

**History View:**
- Execution list for selected task
- Log viewer with stdout/stderr separation
- Scrollable logs with proper bounds checking
- Duration, exit code, and timestamp display

**Keybindings:**
- `n` - New task
- `e` - Edit selected task
- `d` - Delete task
- `h` - View execution history
- `f` - Cycle status filters
- `r` - Refresh task list
- `↑/↓` - Navigate tasks
- `Enter` - View full details (modal)
- `Esc` - Return to previous view
- `q` - Quit application

### 2. CLI Commands ✅

```bash
# Task Management
bcron add <command> --at <time> --name <name> [--timezone <tz>]
bcron list [--pending] [--status <status>]
bcron delete <id>
bcron run <id>              # Execute task immediately
bcron logs <id> [--all]     # View latest execution logs
bcron history <id>          # View all executions

# Daemon Control
bcron daemon start          # Start scheduler daemon
bcron daemon stop           # Stop daemon gracefully
bcron daemon status         # Real-time status with PID, uptime, task counts

# Info
bcron version
bcron --help
```

**Protected Scheduling:**
- `add` and `run` commands check if daemon is running
- Prevents tasks from being scheduled without execution capability
- Clear error messages with instructions to start daemon

### 3. Daemon Status - Real Data 🎯

Shows actual process information instead of placeholder data:

```
Scheduler Daemon Status
=======================
Status:  Running ✓
PID:     64921          # From PID file
Uptime:  1m 35s         # From ps command
Tasks:   2 pending, 0 running  # From database query
```

### 4. Task Execution

**Command Execution:**
- Simple commands: `sh -c "command"`
- Script detection: paths starting with `/`, `./`, `~/`
- Shebang parsing: reads first line of script
- Extension fallback: .sh, .py, .rb, .pl, .js, .php
- Default timeout: 1 hour (configurable)
- Captures: stdout, stderr, exit code, duration

**Scheduler Behavior:**
- Polls database every 30 seconds
- Queries: `status='pending' AND scheduled_time <= NOW()`
- Concurrent execution: up to 10 tasks simultaneously
- Task states: pending → running → completed/failed
- Full execution logging to database

---

## Configuration

### Database Location
```
~/.config/bcron/bcron.db
```

### PID File
```
~/.config/bcron/bcron.pid
```

### Daemon Settings
- **Polling interval:** 30 seconds
- **Max concurrent tasks:** 10
- **Default timeout:** 1 hour

---

## Troubleshooting

### Daemon Won't Start
```bash
# Check if already running
./bin/bcron daemon status

# Remove stale PID file
rm ~/.config/bcron/bcron.pid

# Start daemon
./bin/bcron-scheduler start
```

### Can't Add Tasks
```
⚠️  Warning: Scheduler daemon is not running!
```
**Solution:** Start the daemon first: `./bin/bcron-scheduler start`

### Tasks Not Executing
```bash
# 1. Verify daemon is running
./bin/bcron daemon status

# 2. Check task status
./bin/bcron list

# 3. View task logs
./bin/bcron logs <task-id>
```

---

## Development Commands

```bash
# Build both binaries
./build.sh

# Or manually
go build -o bin/bcron ./cmd/bcron/
go build -o bin/bcron-scheduler ./cmd/scheduler/

# Run with race detector
go run -race ./cmd/bcron/

# Clean build
rm -rf bin/
go clean -cache
go mod tidy
```

---

## Project Status: ✅ PRODUCTION READY

bcron is fully functional and ready for production use:

✅ **Core Features**
- Task scheduling with timezone support
- Background daemon execution
- CLI for all operations
- Interactive TUI with split-pane view
- Execution history with full logging

✅ **Quality**
- No known bugs
- Comprehensive error handling
- Safe concurrent operations
- Proper resource cleanup
- Graceful shutdown

✅ **User Experience**
- Intuitive TUI navigation
- Clear error messages
- Visual feedback throughout
- Protected operations (daemon check)
- Helpful documentation

**The project is ready for daily use!** 🚀

---

*Last Updated: 2026-02-04*
*Development Time: ~3 hours with parallel agents*
*Lines of Code: ~3,500*
