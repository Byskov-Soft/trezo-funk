# Package Structure Documentation

This document describes the organization principles and conventions for the trezo-funk codebase. Following these patterns ensures consistency, maintainability, and discoverability as the codebase grows.

## Overview

The trezo-funk project follows standard Go project layout conventions with a layered architecture:

- **cmd/**: Application entry points
- **internal/**: Private application code
  - **server/**: HTTP server logic
    - **api/**: HTTP handler functions
    - **service/**: Business logic services
    - **middleware/**: HTTP middleware
  - **database/**: Database connection and query operations
  - **config/**: Configuration management
  - **utils/**: Shared utility functions
  - **binary/**: Binary validation and management

## API Handler Organization (`internal/server/api/`)

### Core Handlers

Core HTTP handlers remain in the root `internal/server/api/` directory:

- `deploy.go` - Function deployment endpoint
- `funk.go` - Function execution endpoint
- `health.go` - Health check endpoint
- `test.go` - Test endpoint
- `resource_delete.go` - Resource deletion endpoint
- `status.go` - Status endpoint

These handlers serve different purposes and don't form a cohesive domain, so they remain at the root level.

### Grouped Handlers

Related handlers that form a cohesive domain are grouped into subdirectories:

#### Process Management (`internal/server/api/process/`)

Process management endpoints are grouped together:

- `start.go` - Start process handler
- `stop.go` - Stop process handler
- `enable.go` - Enable process handler
- `disable.go` - Disable process handler

**Rationale**: These four endpoints represent a cohesive domain (process lifecycle management) and benefit from being grouped together for discoverability.

### Shared Utilities

Shared utility files remain in the root `internal/server/api/` directory:

- `response.go` - JSON response utilities (`RespondJSON`, `RespondSuccess`)
- `errors.go` - Error handling utilities (`HandleDeploymentError`, `HandleDeletionError`, `HandleProcessManagementError`)
- `status.go` - Status-related utilities

These utilities are used across multiple handlers and remain accessible to all handler packages.

### Guidelines for Future Handlers

- **Group handlers** when they form a cohesive domain (3+ related endpoints)
- **Keep handlers flat** if they serve distinct purposes
- **Evaluate grouping** on a case-by-case basis - only group when it improves discoverability
- **Use subdirectories** for domain-specific handlers, not for HTTP method grouping

## Service Package Organization (`internal/server/service/`)

### Structure Pattern

Each service is organized in its own subdirectory following consistent patterns:

```
internal/server/service/
├── deleter/          # Deletion service
│   ├── deleter.go
│   └── deleter_test.go
├── deployer/         # Deployment service
│   ├── deployer.go
│   └── deployer_test.go
├── processmanager/   # Process management service
│   ├── processmanager.go
│   ├── process_start.go
│   ├── process_stop.go
│   ├── process_enable_disable.go
│   ├── process_helpers.go
│   └── processmanager_test.go
├── processrunner/    # Process execution service
│   └── processrunner.go
├── runner/           # Function execution service
│   ├── runner.go
│   └── runner_test.go
└── scheduler/        # Process scheduler service
    └── scheduler.go
```

### Naming Conventions

- **Directory name** matches the service name (e.g., `deleter/` contains `DeletionService`)
- **Main service file** is named after the service (e.g., `deleter.go`, `processmanager.go`)
- **Test files** follow Go conventions (`*_test.go`)
- **Helper files** are named descriptively (e.g., `process_helpers.go`, `process_start.go`)

### File Organization

- **Single-file services**: Simple services with all logic in one file (e.g., `scheduler`, `processrunner`)
- **Multi-file services**: Complex services split into logical files:
  - Main service file with core types and constructor
  - Helper files for specific operations (e.g., `process_start.go`, `process_stop.go`)
  - Shared helper utilities when needed

### Guidelines for Future Services

- **One service per directory** - each service gets its own subdirectory
- **Consistent naming** - directory name matches service name
- **Logical file organization** - split files when service grows beyond ~500 lines or has distinct operations
- **Keep related code together** - helper files should be clearly related to the service

## Database Query Layer (`internal/database/`)

### File Organization

Database query operations follow a consistent pattern:

- **Query files**: One query operation per file with `query-` prefix
  - `query-upsert.go` - Function upsert operations
  - `query-delete.go` - Function deletion operations
  - `query-metadata.go` - Function metadata retrieval
  - `query-binary.go` - Function binary retrieval
  - `query-envvars.go` - Function environment variable retrieval
  - `query-process.go` - Process management operations

- **Core files**:
  - `database.go` - Database connection and main DB struct
  - `interfaces.go` - Database operation interfaces
  - `types.go` - Shared database types
  - `schema.go` - Database schema definitions

### Guidelines

- **One query per file** - each query file contains a single query operation or closely related queries
- **Clear naming** - `query-<operation>.go` pattern makes queries easy to find
- **Interface organization** - all interfaces defined in `interfaces.go`
- **Type organization** - shared types in `types.go`

## Utility Package (`internal/utils/`)

Utilities are organized by domain into focused files:

- `paths.go` - File path generation and resolution
- `id.go` - Unique ID generation
- `files.go` - File cleanup and filesystem operations
- `http.go` - HTTP response formatting
- `env.go` - Environment variable manipulation
- `json.go` - JSON validation

### Guidelines

- **Pure functions** - utilities contain no business logic
- **No internal dependencies** - utilities don't depend on other internal packages (except possibly config)
- **Domain-focused files** - each file contains related utilities
- **Well-documented** - all utilities are documented and tested

## Package Size Guidelines

### File Count

- **Maximum 10 files** per package (excluding test files)
- **Split packages** if they exceed this limit and have clear logical boundaries

### Line Count

- **Maximum 2000 lines** per package (excluding test files)
- **Split packages** if they exceed this limit and have clear logical boundaries

### Current Package Sizes

- `internal/server/api/`: 12 files, ~641 lines ✅
- `internal/server/service/`: 10 files total across all services ✅
- `internal/database/`: 10 files, ~703 lines ✅

All packages are within acceptable limits.

## Import Path Conventions

### Handler Imports

Handlers in subdirectories import shared utilities from the parent package:

```go
package process

import (
    "trezo-funk/internal/server/api"  // Import parent package for utilities
    // ... other imports
)

func ProcessStart(...) {
    api.HandleProcessManagementError(w, err)  // Use parent package utilities
    api.RespondJSON(w, http.StatusOK, result)
}
```

### Service Imports

Services import from other packages using full paths:

```go
import (
    "trezo-funk/internal/database"
    "trezo-funk/internal/utils"
)
```

## Best Practices

1. **Group related functionality** - Use subdirectories when handlers/services form cohesive domains
2. **Keep it simple** - Don't over-organize - only group when it improves discoverability
3. **Consistent naming** - Follow established patterns for directory and file names
4. **Logical organization** - Split files when code grows, but keep related code together
5. **Document decisions** - When creating new organizational patterns, document the rationale

## Examples

### Adding a New Handler Group

If you need to add a new group of related handlers (e.g., authentication handlers):

1. Create subdirectory: `internal/server/api/auth/`
2. Create handler files: `login.go`, `logout.go`, `refresh.go`
3. Use `package auth` in handler files
4. Import shared utilities: `import "trezo-funk/internal/server/api"`
5. Update router: `import "trezo-funk/internal/server/api/auth"`

### Adding a New Service

1. Create subdirectory: `internal/server/service/newservice/`
2. Create main file: `newservice.go` with `package newservice`
3. Add constructor: `func New(...) *NewService`
4. Add test file: `newservice_test.go`
5. Split into helper files if service grows beyond ~500 lines

## References

- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Effective Go - Package Names](https://go.dev/doc/effective_go#package-names)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)

