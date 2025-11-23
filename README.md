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

## API Endpoints

### Health Check

**GET** `/health`

Returns the health status of the application and database connection.

**Response:**

```json
{
  "status": "healthy",
  "database": "connected"
}
```

**Status Codes:**

- `200 OK`: Service is healthy
- Database status will be "connected" or "disconnected"

## Environment Variables

### Database Configuration

| Variable           | Description                 | Default     |
| ------------------ | --------------------------- | ----------- |
| `DB_HOST`          | Database host               | `localhost` |
| `DB_PORT`          | Database port               | `5432`      |
| `DB_USER`          | Database user               | _required_  |
| `DB_PASSWORD`      | Database password           | _required_  |
| `DB_NAME`          | Database name               | _required_  |
| `DB_MAX_CONNS`     | Maximum connections in pool | `10`        |
| `DB_MIN_CONNS`     | Minimum connections in pool | `2`         |
| `DB_MAX_IDLE_TIME` | Connection idle timeout     | `10m`       |

### HTTP Server Configuration

| Variable               | Description             | Default   |
| ---------------------- | ----------------------- | --------- |
| `SERVER_HOST`          | Server binding address  | `0.0.0.0` |
| `SERVER_PORT`          | Server listening port   | `8080`    |
| `SERVER_READ_TIMEOUT`  | Request read timeout    | `15s`     |
| `SERVER_WRITE_TIMEOUT` | Response write timeout  | `15s`     |
| `SERVER_IDLE_TIMEOUT`  | Keep-alive idle timeout | `60s`     |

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

[Add your license here]
