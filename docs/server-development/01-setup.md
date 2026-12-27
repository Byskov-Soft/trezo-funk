# Server Setup Guide

This guide covers setting up the trezo-funk server for development.

## Prerequisites

- Go 1.25 or later
- PostgreSQL (any version compatible with pgx v5)
- Docker and Docker Compose (for the tests, and optionally the database)
- [Task](https://taskfile.dev) (optional, for convenient commands)

## Development with Docker Compose (recommended)

For development, run the server with [`docker-compose.yml` of `trezo-functions`](../../../trezo-functions/docker-compose.yml). It also starts the server's database and the database of the functions, so you can try your changes with real functions.

With `trezo-functions` checked out next to this repository and its `.env` in place (copy `.env-example`):

```bash
cd ../trezo-functions
docker compose up -d --wait
docker compose logs -f trezo-funk
```

The server is at `http://localhost:8080`, or the `FUNK_PORT` set in that `.env`. To deploy the functions, see [the development guide of `trezo-functions`](../../../trezo-functions/docs/project/development.md).

**Image and hot reload.** The compose file builds [`Dockerfile.dev`](../../Dockerfile.dev) of this repository and mounts the repository into the container, where [Air](https://github.com/air-verse/air) (`.air.toml`) rebuilds and restarts the server when a Go file changes. The paths are relative to the compose file (`../trezo-funk`); if your checkout is elsewhere, set `TREZO_FUNK_SOURCE`.

- A failed build is reported only in the log. A server that still answers may be running the previous build.
- After changing `go.mod` or `Dockerfile.dev`, run `docker compose up -d --build`.
- The Delve debugger is in the image, but nothing starts it.
- Settings come from the compose file. A variable that it does not set can also come from `.env` of this repository.

The `Dockerfile` of this repository builds the production image, which the `trezo` repository uses. It has no hot reload.

## Running the Server on the Host

1.  **Database**: Ensure PostgreSQL is running. You can use Docker for it:
    ```bash
    docker run -d --name trezo-funk-db -p 127.0.0.1:5432:5432 \
      -e POSTGRES_DB=trezo_funk -e POSTGRES_PASSWORD=postgres postgres:18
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
