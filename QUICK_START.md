# Quick Start Guide

## 🚀 Run Your First Demo

### Step 1: See All Go Concepts in Action

```bash
cd /home/sucth/Programming/Projects/Golang-Practice
CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode=demo
```

**Or use the helper script:**

```bash
./run.sh -mode=demo
```

This will demonstrate:

- Structs and Methods
- Interfaces
- Error Handling
- Concurrency (Goroutines & Channels)
- JSON Operations
- Pointers
- Slices and Maps

### Step 2: Try the CLI Mode

```bash
CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode=cli
# Or: ./run.sh -mode=cli
```

This creates tasks, lists them, and saves to a file.

### Step 3: Start the HTTP Server

```bash
CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode=server -port=8080
# Or: ./run.sh -mode=server -port=8080
```

Then in another terminal, test it:

```bash
# Health check
curl http://localhost:8080/health

# Create a task
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"Learn Go","description":"Master Go programming","priority":"high"}'

# List all tasks
curl http://localhost:8080/tasks
```

## 📖 Learning Order

1. **Read the Structure Guide**: `GOLANG_PROJECT_STRUCTURE.md`
2. **Run Demo Mode**: See all concepts
3. **Read the Code**: Start with `internal/models/task.go`
4. **Experiment**: Modify code and see what happens
5. **Run Tests**: `go test ./internal/services/...`

## 🎯 Key Files to Study

1. **`internal/models/task.go`** - Structs, methods, interfaces
2. **`internal/services/task_service.go`** - Business logic, mutex, file I/O
3. **`internal/handlers/task_handler.go`** - HTTP server, routing
4. **`pkg/utils/demo.go`** - All Go concepts demonstrated
5. **`cmd/taskmanager/main.go`** - Application entry point

## ✅ Verify Everything Works

```bash
# Check Go version
go version

# Verify module
go mod verify

# Run tests
go test ./...

# Build the project
CGO_ENABLED=0 go build -o taskmanager cmd/taskmanager/main.go
```

## 💡 Next Steps

After running the demo and understanding the code:

1. Modify the Task model to add new fields
2. Add new endpoints to the HTTP server
3. Create your own service
4. Write more tests
5. Build your own project!

Happy Learning! 🎉
