#!/bin/bash

set -e

echo "Building bash-cron..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build CLI/TUI binary
echo "Building bcron CLI/TUI..."
go build -o bin/bcron ./cmd/bcron/

# Build scheduler daemon
echo "Building bcron-scheduler daemon..."
go build -o bin/bcron-scheduler ./cmd/scheduler/

echo ""
echo "Build complete!"
echo "Binaries created:"
echo "  - bin/bcron (CLI/TUI)"
echo "  - bin/bcron-scheduler (daemon)"
echo ""
echo "Quick start:"
echo "  1. Start daemon: ./bin/bcron-scheduler start"
echo "  2. Launch TUI:   ./bin/bcron"
echo "  3. Or use CLI:   ./bin/bcron add \"echo hello\" --at \"2026-02-05 12:00 UTC\""
