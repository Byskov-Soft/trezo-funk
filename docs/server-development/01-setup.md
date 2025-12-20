# Server Setup Guide

This guide covers setting up the trezo-funk server for development.

## Prerequisites

- Go 1.25 or later
- PostgreSQL (any version compatible with pgx v5)
- Docker and Docker Compose (optional, but recommended for database)
- [Task](https://taskfile.dev) (optional, for convenient commands)

## Quick Start (Docker)

The easiest way to get started is using Docker Compose, which sets up both the database and the application with hot reload.

```bash
# 1. Clone repository
git clone <repository-url>
cd trezo-funk

# 2. Configure environment
cp .env-example .env

# 3. Start services (Database + App with Air hot-reload)
task up
# Or: docker-compose up -d
```

The server will be available at `http://localhost:8080`.
Delve debugger is available on port `2345`.

## Manual Setup (No Docker)

If you prefer running the application directly on your host:

1.  **Database**: Ensure PostgreSQL is running. You can use Docker for just the DB:
    ```bash
    task pg:up
    # Or: docker-compose up -d trezo-funk-postgres
    ```

2.  **Configuration**: Update `.env` with your database credentials.
    ```env
    FUNK_DB_HOST=localhost
    FUNK_DB_PORT=5432
    FUNK_DB_USER=postgres
    FUNK_DB_PASSWORD=postgres
    FUNK_DB_NAME=trezo_funk
    ```

3.  **Run**:
    ```bash
    go mod download
    task run
    # Or: go run cmd/server/main.go
    ```

## Health Check

Verify the server is running:

```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "healthy",
  "database": "connected"
}
```
