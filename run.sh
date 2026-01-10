#!/bin/bash
# Helper script to run the task manager with a default mode and explanation of modes
#
# Modes:
# - server: Runs the application as a web server (default mode if no flag is passed).
# - cli: Provides a terminal-based interface for managing tasks.
# - demo: Demonstrates Go programming concepts and features.

# Default mode
MODE="server"

# Check if a mode is passed as an argument
if [[ "$1" == "-mode="* ]]; then
  MODE="${1#-mode=}"
  shift # Remove the mode argument from the list
fi

# Run the application with the specified or default mode
CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode="$MODE" "$@"

