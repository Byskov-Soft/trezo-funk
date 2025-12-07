# Trezo Funk

A serverless function execution framework built with Go, Chi, and PostgreSQL.

## Overview

Trezo Funk provides a foundational HTTP server with PostgreSQL connectivity for building serverless function execution capabilities. The application uses Chi for routing and pgx for high-performance PostgreSQL access.

## Features

- **HTTP Server**: Chi v5 router with middleware (logging, recovery, request ID, real IP)
- **Database**: PostgreSQL connectivity via pgx v5 with connection pooling
- **Configuration**: Environment-based configuration with .env support
- **Docker**: Full Docker Compose setup for local development
- **Hot Reload**: Air integration for automatic rebuilds during development
- **Health Check**: `/health` endpoint for monitoring server and database status
- **Long-Running Processes**: Support for deploying background workers, daemons, and persistent services with automatic restart on failure

## Prerequisites

Choose one of the following development setups:

- **Docker setup**: Docker and Docker Compose
- **Local setup**: Go 1.25 and PostgreSQL

[Task](https://taskfile.dev) is optional but recommended for convenient development commands.

## Quick Start

1. Clone the repository:

```bash
git clone <repository-url>
cd trezo-funk
```

2. Copy the example environment file:

```bash
cp .env-example .env
```

3. Choose your development setup:

- **[Developing with Docker](docs/developing-with-docker.md)** - Recommended for most developers
- **[Developing without Docker](docs/developing-without-docker.md)** - For local Go development

See the respective guides for detailed setup instructions.

## User Documentation

For function and process creators, see the **[User Documentation Index](docs/user/INDEX.md)** which covers:

- Deploying and managing functions and processes
- Function implementation details (payload handling, function-to-function calls)
- Process implementation details (configuration, lifecycle, invoking functions)
- User authentication setup (JWT-based login and sign-up functions)

## Project Structure

```
trezo-funk/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── database/
│   │   └── database.go          # Database connection handling
│   └── server/
│       └── server.go            # HTTP server setup and routing
├── docs/
│   ├── developing-with-docker.md    # Docker development guide
│   ├── developing-without-docker.md  # Local development guide
│   └── tutorial/                    # Tutorial documentation
├── .air.toml                    # Air hot reload configuration
├── .env-example                 # Environment variables template
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Production Docker image
├── Dockerfile.dev               # Development Docker image with hot reload
├── go.mod                       # Go module definition
├── Taskfile.yml                 # Task runner configuration
└── README.md                    # This file
```

## Authentication

Trezo Funk uses API key authentication to protect all API endpoints (except `/health`). Requests must include an `Authorization` header with a Bearer token.

### Generating an API Key

```bash
# Generate a secure 64-character API key
openssl rand -hex 32
```

### Using the API Key

Include the API key in the `Authorization` header of all requests to protected endpoints:

```bash
curl -H "Authorization: Bearer your-api-key-here" \
  http://localhost:8080/api/test
```

### Disabling Authentication (Testing Only)

For testing environments, authentication can be disabled:

```bash
export DISABLE_AUTH=true
```

**⚠️ WARNING**: Never use `DISABLE_AUTH=true` in production. This completely bypasses authentication and allows unrestricted access to all endpoints.

## API Endpoints

### Public Endpoints

The following endpoints are **public** (no authentication required):

- **GET** `/health` - Returns the health status of the application and database connection.

  **Response:**

  ```json
  {
    "status": "healthy",
    "database": "connected"
  }
  ```

  **Status Codes:** `200 OK` - Service is healthy (database status will be "connected" or "disconnected")

- **POST** `/api/auth/login` - Authenticates a user and returns a JWT token. Requires a deployed "login" function.

- **POST** `/api/auth/sign-up` - Registers a new user. Requires a deployed "sign-up" function.

For detailed information about implementing authentication functions, see [User Authentication](docs/user/USER_AUTHENTICATION.md).

### Protected Endpoints

All other endpoints under `/api/*` require authentication:

- **Function execution** (`POST /api/funk/{function-name}`) - Use JWT tokens obtained from `/api/auth/login`:

  ```
  Authorization: Bearer <jwt-token>
  ```

- **Management endpoints** (require API key authentication):

  - `POST /api/deploy` - Deploy or update functions/processes
  - `DELETE /api/resource/{name}/delete` - Delete functions or processes
  - `GET /api/status` - Get status of all functions and processes
  - `POST /api/process/{process-name}/*` - Process stop, start, etc

## Long-Running Processes

Trezo Funk supports deploying long-running processes (background workers, daemons, web servers) that run continuously and are automatically restarted if they crash.

### Deploying a Long-Running Process

To deploy a function as a long-running process, include `PROCESS=true` in the environment variables during deployment:

```bash
curl -X POST http://localhost:8080/api/deploy \
  -H "Authorization: Bearer your-api-key" \
  -F "name=my-worker" \
  -F "file=@worker.bin" \
  -F 'env={"PROCESS":"true","WORKER_CONFIG":"value"}'
```

**Important Notes:**

- `PROCESS=true` is a special flag that is **not stored** in the database environment table
- The process starts immediately after successful deployment
- If you re-deploy a function with `PROCESS=true`, the existing process is stopped (SIGTERM, then SIGKILL if needed) before starting the new version
- Processes are monitored by a scheduler that checks their health every 30 seconds
- If a process crashes, it is automatically restarted up to `MAX_PROCESS_TRY` times (default: 10)
- After exceeding the restart limit, the process is no longer monitored (PID is cleared from database)

### Process Lifecycle

1. **Deployment**: When you deploy with `PROCESS=true`, the system:

   - Validates the binary (full filesystem checks)
   - Stops any existing process for that function (if re-deploying)
   - Starts the new process in the background
   - Stores the process PID in the database

2. **Monitoring**: A background scheduler:

   - Checks process health every 30 seconds
   - Detects if processes have crashed (PID no longer exists)
   - Automatically restarts failed processes
   - Increments restart count for each restart attempt

3. **Restart Limits**: To prevent infinite restart loops:
   - Each process has a `restart_count` that tracks restart attempts
   - The `MAX_PROCESS_TRY` environment variable sets the global limit (default: 10)
   - Once the limit is reached, the process is no longer monitored

### Example: Deploying a Background Worker

```bash
# Build your worker binary
go build -o worker.bin ./cmd/worker

# Deploy as long-running process
curl -X POST http://localhost:8080/api/deploy \
  -H "Authorization: Bearer your-api-key" \
  -F "name=background-worker" \
  -F "description=Processes background jobs" \
  -F "file=@worker.bin" \
  -F 'env={"PROCESS":"true","WORKER_QUEUE":"jobs","LOG_LEVEL":"info"}'
```

The worker will start immediately and run continuously. If it crashes, it will be automatically restarted (up to the limit).

## Environment Variables

### Database Configuration

| Variable                | Description                 | Default     |
| ----------------------- | --------------------------- | ----------- |
| `FUNK_DB_HOST`          | Database host               | `localhost` |
| `FUNK_DB_PORT`          | Database port               | `5432`      |
| `FUNK_DB_USER`          | Database user               | _required_  |
| `FUNK_DB_PASSWORD`      | Database password           | _required_  |
| `FUNK_FUNK_DB_NAME`     | Database name               | _required_  |
| `FUNK_DB_MAX_CONNS`     | Maximum connections in pool | `10`        |
| `FUNK_DB_MIN_CONNS`     | Minimum connections in pool | `2`         |
| `FUNK_DB_MAX_IDLE_TIME` | Connection idle timeout     | `10m`       |

### HTTP Server Configuration

| Variable               | Description             | Default   |
| ---------------------- | ----------------------- | --------- |
| `SERVER_HOST`          | Server binding address  | `0.0.0.0` |
| `SERVER_PORT`          | Server listening port   | `8080`    |
| `SERVER_READ_TIMEOUT`  | Request read timeout    | `15s`     |
| `SERVER_WRITE_TIMEOUT` | Response write timeout  | `15s`     |
| `SERVER_IDLE_TIMEOUT`  | Keep-alive idle timeout | `60s`     |

### Authentication Configuration

| Variable               | Description                                  | Default                               |
| ---------------------- | -------------------------------------------- | ------------------------------------- |
| `API_KEY`              | API key for authentication (min 32 chars)    | _required (unless DISABLE_AUTH=true)_ |
| `DISABLE_AUTH`         | Disable authentication (testing only)        | `false`                               |
| `CORS_ALLOWED_ORIGINS` | Comma-separated list of allowed CORS origins | `*`                                   |

### Function Execution Configuration

| Variable                                                                                     | Description                                            | Default |
| -------------------------------------------------------------------------------------------- | ------------------------------------------------------ | ------- |
| `FUNCTION_EXECUTION_TIMEOUT`                                                                 | Maximum execution time for regular function executions | `30s`   |
| - Only applies to regular function executions via `/api/funk/{function-name}`                |
| - Long-running processes (`PROCESS=true`) are not affected                                   |
| - Functions exceeding this timeout are automatically terminated                              |
| - **Client Note**: Configure your HTTP client timeout to match or slightly exceed this value |

### Process Management Configuration

| Variable          | Description                                         | Default |
| ----------------- | --------------------------------------------------- | ------- |
| `MAX_PROCESS_TRY` | Maximum restart attempts for long-running processes | `10`    |

**Security Notes:**

- `API_KEY` must be at least 32 characters long
- Generate with: `openssl rand -hex 32`
- `DISABLE_AUTH` only accepts exact string `"true"` (case-sensitive)
- Never use `DISABLE_AUTH=true` in production
- `CORS_ALLOWED_ORIGINS` defaults to `*` (allow all) for development
- In production, set `CORS_ALLOWED_ORIGINS` to your frontend domain(s)

## Testing

The project uses a pragmatic testing approach with hybrid tests (mixing real and mocked components) and end-to-end tests.

### Running Tests

```bash
# Run component tests (requires Docker for database)
./bin/test.sh

# Run E2E tests (requires Docker for full stack)
./bin/test-e2e.sh

# Or use Task commands (if installed)
task test        # Component tests
task test:e2e    # E2E tests
```

Each test file includes a comment describing its mocking strategy (what's real vs. mocked). For detailed testing information, see **[Testing Guide](docs/testing.md)**.

## Development

For detailed development instructions, see:

- **[Developing with Docker](docs/developing-with-docker.md)** - Full Docker setup with hot reload
- **[Developing without Docker](docs/developing-without-docker.md)** - Local Go development

### Task Commands

This project uses [Task](https://taskfile.dev) to provide convenient development commands. Install Task from [taskfile.dev/installation](https://taskfile.dev/installation), then use:

```bash
# List all available tasks
task --list

# Build the Go server binary
task build

# Run the server locally
task run

# Start full docker-compose stack
task up

# Stop docker-compose stack
task down

# Start only PostgreSQL service
task pg:up

# Stop PostgreSQL service
task pg:down
```

See the development guides for more details on using these commands.

## Architecture

### Configuration Management

The application loads configuration from environment variables using the `internal/config` package. In development, it automatically loads `.env` files via godotenv. Required variables are validated on startup.

### Database Connection

The `internal/database` package manages a pgx connection pool with:

- Automatic retry logic with exponential backoff
- Health checks every minute
- Graceful connection cleanup on shutdown
- Configurable pool size and idle timeout

### HTTP Server

The `internal/server` package sets up a Chi router with:

- Request ID tracking
- Real IP detection
- Request/response logging
- Panic recovery
- Graceful shutdown handling

## Troubleshooting

See the development guides for troubleshooting specific to your setup:

- [Docker troubleshooting](docs/developing-with-docker.md#troubleshooting)
- [Local development troubleshooting](docs/developing-without-docker.md#troubleshooting)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

## License

MIT
