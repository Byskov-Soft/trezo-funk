# Developing without Docker

This guide covers setting up and running the Trezo Funk application locally without Docker.

## Prerequisites

- Go 1.25 or later
- PostgreSQL (any version compatible with pgx v5)
- [Task](https://taskfile.dev) (optional, for convenient commands)

## Database Setup

You have two options for running PostgreSQL:

### Option 1: Use any PostgreSQL server

You can use any PostgreSQL installation:

- Local PostgreSQL installation
- Remote PostgreSQL server
- Managed PostgreSQL service (AWS RDS, Google Cloud SQL, etc.)

Just ensure the database is accessible and configure the connection in your `.env` file.

### Option 2: Use Docker for PostgreSQL only

If you prefer to run the application locally but use Docker for the database:

```bash
# Start only PostgreSQL from docker-compose
task pg:up

# Or manually
docker-compose up -d trezo-funk-postgres
```

This starts only the PostgreSQL container, leaving the application to run on your host machine.

## Setup Steps

1. Clone the repository:

```bash
git clone <repository-url>
cd trezo-funk
```

2. Copy and configure environment variables:

```bash
cp .env-example .env
# Edit .env with your database credentials
```

3. Install Go dependencies:

```bash
go mod download
```

4. Run the application:

```bash
# Using Task (recommended)
task run

# Or using go run directly
go run cmd/server/main.go
```

5. Test the health endpoint:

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

## Environment Configuration

Ensure your `.env` file has the correct database connection settings:

```env
FUNK_DB_HOST=localhost
FUNK_DB_PORT=5432
FUNK_DB_USER=postgres
FUNK_DB_PASSWORD=postgres
FUNK_DB_NAME=trezo_funk
```

If using Docker for PostgreSQL only, these default values will work. For other PostgreSQL installations, adjust accordingly.

## Building

Build the application binary:

```bash
# Using Task
task build

# Or manually
go build -o server ./cmd/server
```

The binary will be created as `./server` in the project root.

## Running Tests

```bash
go test ./...
```

## Troubleshooting

### Database Connection Issues

1. Verify PostgreSQL is running and accessible:

```bash
# If using Docker for PostgreSQL
docker-compose ps trezo-funk-postgres

# Test connection manually
psql -h localhost -U postgres -d trezo_funk
```

2. Check your `.env` file has correct credentials

3. Verify the database exists:

```bash
psql -h localhost -U postgres -c "CREATE DATABASE trezo_funk;"
```

### Port Already in Use

If port 8080 is already in use, change `SERVER_PORT` in your `.env` file.

### Go Module Issues

If you encounter module-related errors:

```bash
go mod tidy
go mod download
```
