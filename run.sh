#!/bin/bash
# Helper script to run the task manager without CGO issues

CGO_ENABLED=0 go run cmd/taskmanager/main.go "$@"

