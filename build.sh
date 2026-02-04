#!/bin/bash

set -e

echo "Building bcron..."

# Create bin directory if it doesn't exist
mkdir -p bin

# Build unified binary
echo "Building bcron (unified CLI/TUI/daemon)..."
go build -o bin/bcron ./cmd/bcron/

# Get binary size
BINARY_SIZE=$(du -h bin/bcron | cut -f1)

echo ""
echo "Build complete!"
echo "Binary created: bin/bcron (${BINARY_SIZE})"
echo ""
echo "Quick start:"
echo "  1. Start daemon: ./bin/bcron daemon start"
echo "  2. Check status: ./bin/bcron daemon status"
echo "  3. Launch TUI:   ./bin/bcron"
echo "  4. Or use CLI:   ./bin/bcron add \"echo hello\" --at \"2026-02-05 12:00 UTC\""
