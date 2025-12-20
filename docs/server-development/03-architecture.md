# Server Architecture & Package Structure

The trezo-funk server follows a standard Go project layout with a layered architecture.

![Server Architecture](diagrams/server-architecture.svg)

## Directory Structure

```
cmd/
  server/          # Main application entry point
internal/
  server/          # HTTP server logic
    api/           # HTTP handlers (Controllers)
    middleware/    # HTTP middleware
    service/       # Business logic (Services)
  database/        # Data access layer
  config/          # Configuration loading
  utils/           # Shared utilities
```

## API Handlers (`internal/server/api/`)

Handlers are responsible for parsing requests, calling services, and formatting responses.

- **Root Handlers**: Core endpoints like `deploy.go`, `funk.go`, `health.go` reside at the root of `api/`.
- **Grouped Handlers**: Cohesive domains are grouped in subdirectories (e.g., `api/process/` for process management).

## Services (`internal/server/service/`)

Business logic is encapsulated in services. Each service has its own package in `internal/server/service/`.

- **Naming**: Directory name matches service name (e.g., `runner/` for `RunnerService`).
- **Structure**:
  ```
  internal/server/service/runner/
  ├── runner.go        # Main service implementation
  └── runner_test.go   # Service tests
  ```

## Database Layer (`internal/database/`)

Handles all interactions with the PostgreSQL database.
- Uses `pgx` driver.
- Queries are defined in `query-*.go` files.
- `schema.go` handles database migrations/schema setup.

## Key Concepts

- **Function Execution**: Handled by `RunnerService`. It executes the binary associated with a function.
- **Process Management**: Handled by `ProcessManagerService`. Manages long-running background processes.
- **Deployment**: Handled by `DeployerService`. Manages storing binaries and metadata.
