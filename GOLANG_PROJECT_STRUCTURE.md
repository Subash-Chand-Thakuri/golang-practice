# Go Project Structure Guide

## Standard Go Project Layout

```
project-root/
├── cmd/                    # Application entry points (main packages)
│   ├── app1/
│   │   └── main.go
│   └── app2/
│       └── main.go
├── internal/               # Private application code (not importable by other projects)
│   ├── config/
│   ├── handlers/
│   ├── models/
│   └── services/
├── pkg/                    # Public library code (importable by other projects)
│   ├── utils/
│   └── helpers/
├── api/                    # API definitions (OpenAPI/Swagger, protocol buffer files)
├── web/                    # Web application specific components
│   ├── static/            # Static files (CSS, JS, images)
│   └── templates/         # HTML templates
├── configs/               # Configuration files
├── scripts/               # Build and deployment scripts
├── test/                  # Additional test files
├── docs/                  # Documentation
├── deployments/           # Deployment configurations
├── examples/              # Example applications
├── go.mod                 # Go module file (dependency management)
├── go.sum                 # Checksums for dependencies
├── Makefile               # Build automation (optional)
├── .gitignore
└── README.md

```

## Key Directories Explained

### 1. `cmd/` - Command Applications

- Contains the `main` packages for your applications
- Each subdirectory is a separate application
- Example: `cmd/server/main.go`, `cmd/cli/main.go`

### 2. `internal/` - Private Application Code

- Code that is specific to your application
- Cannot be imported by other Go projects
- Organized by feature or layer (handlers, services, models)

### 3. `pkg/` - Public Library Code

- Code that can be imported by other projects
- Reusable packages
- Example: utility functions, shared libraries

### 4. `api/` - API Definitions

- OpenAPI/Swagger specs
- Protocol buffer definitions
- gRPC definitions

### 5. `web/` - Web Assets

- Static files
- Templates
- Frontend assets

## Go Module System

### `go.mod` File

- Defines the module path and dependencies
- Created with: `go mod init <module-name>`
- Example: `go mod init github.com/username/project`

### `go.sum` File

- Contains checksums for dependencies
- Automatically generated
- Ensures dependency integrity

## Best Practices

1. **One main package per application** - Put in `cmd/`
2. **Package naming** - Use lowercase, single word when possible
3. **Internal packages** - Use `internal/` for app-specific code
4. **Public packages** - Use `pkg/` for reusable code
5. **Test files** - Same package, suffix `_test.go`
6. **Documentation** - Use comments starting with package name

## Simple Project Structure (For Learning)

For smaller projects, you can use a simpler structure:

```
project/
├── main.go              # Entry point
├── models/              # Data structures
├── handlers/            # Request handlers
├── services/            # Business logic
├── utils/               # Helper functions
├── config/              # Configuration
├── go.mod
└── README.md
```

## Module Initialization

```bash
# Initialize a new Go module
go mod init github.com/yourusername/projectname

# Add dependencies
go get package-name

# Download all dependencies
go mod download

# Tidy dependencies (remove unused)
go mod tidy
```

## Building and Running

```bash
# Run the application
go run main.go

# Build executable
go build -o app main.go

# Install to $GOPATH/bin
go install

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```
