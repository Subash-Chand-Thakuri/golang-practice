# Troubleshooting Guide

## Issue: CGO Compilation Error

### Error Message

```
# runtime/cgo
gcc: fatal error: cannot execute 'cc1': execvp: No such file or directory
compilation terminated.
```

### What is CGO?

CGO allows Go programs to call C code. By default, Go has CGO enabled (`CGO_ENABLED=1`), which means it tries to use a C compiler (gcc) even when you don't need it.

### Why This Happens

1. **CGO is enabled by default** - Go tries to use C bindings
2. **gcc is installed but incomplete** - The `cc1` backend compiler might be missing or in a different location
3. **PATH issues** - When Go invokes gcc, it can't find the `cc1` executable

### Solution 1: Disable CGO (Recommended for This Project)

Since this project doesn't use any C code, the easiest solution is to disable CGO:

#### Option A: Set Environment Variable (Temporary)

```bash
export CGO_ENABLED=0
go run cmd/taskmanager/main.go -mode=demo
```

#### Option B: Disable CGO for Single Command

```bash
CGO_ENABLED=0 go run cmd/taskmanager/main.go -mode=demo
```

#### Option C: Add to Your Shell Profile (Permanent)

Add this to your `~/.zshrc`:

```bash
export CGO_ENABLED=0
```

Then reload:

```bash
source ~/.zshrc
```

### Solution 2: Fix gcc Installation

If you need CGO for other projects:

```bash
# On Ubuntu/Debian
sudo apt-get update
sudo apt-get install --reinstall gcc gcc-multilib build-essential

# Verify installation
gcc --version
which gcc
```

### Solution 3: Use a Build Script

Create a `run.sh` script:

```bash
#!/bin/bash
CGO_ENABLED=0 go run cmd/taskmanager/main.go "$@"
```

Make it executable:

```bash
chmod +x run.sh
./run.sh -mode=demo
```

### Verify the Fix

After disabling CGO, verify:

```bash
go env CGO_ENABLED  # Should show: 0
go run cmd/taskmanager/main.go -mode=demo
```

## Other Common Issues

### Issue: Module Not Found

```bash
go mod tidy
go mod download
```

### Issue: Permission Denied

```bash
chmod +x taskmanager
```

### Issue: Port Already in Use

```bash
# Use a different port
go run cmd/taskmanager/main.go -mode=server -port=8081
```

## Quick Reference

| Command                      | Description             |
| ---------------------------- | ----------------------- |
| `CGO_ENABLED=0 go run ...`   | Run without CGO         |
| `CGO_ENABLED=0 go build ...` | Build without CGO       |
| `go env CGO_ENABLED`         | Check CGO status        |
| `export CGO_ENABLED=0`       | Disable CGO for session |
