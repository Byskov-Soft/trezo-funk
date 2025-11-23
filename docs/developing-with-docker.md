# Developing with Docker

This guide covers setting up and running the Trezo Funk application using Docker Compose.

## Prerequisites

- Docker and Docker Compose
- [Task](https://taskfile.dev) (optional, for convenient commands)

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

3. Start the services:

```bash
# Using Task (recommended)
task up

# Or using docker-compose directly
docker-compose up -d
```

4. Test the health endpoint:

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

## Services

The docker-compose setup includes:

- **trezo-funk-postgres**: PostgreSQL 18 database
- **trezo-funk-app**: Go application with hot reload via Air

## Hot Reload

The development Docker setup uses [Air](https://github.com/air-verse/air) for automatic rebuilds:

```bash
task up
# Edit any .go file and the server will automatically rebuild
```

## Debugging

The development container exposes port 2345 for [Delve](https://github.com/go-delve/delve) debugging:

```bash
# Delve is pre-installed in the development container
# Configure your IDE to connect to localhost:2345
```

## Managing Services

### Start full stack

```bash
task up
# Or: docker-compose up -d
```

### Stop full stack

```bash
task down
# Or: docker-compose down
```

### Start only PostgreSQL

```bash
task pg:up
# Or: docker-compose up -d trezo-funk-postgres
```

### Stop only PostgreSQL

```bash
task pg:down
# Or: docker-compose stop trezo-funk-postgres
```

### View logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f trezo-funk-app
docker-compose logs -f trezo-funk-postgres
```

### Check service status

```bash
docker-compose ps
```

## Troubleshooting

### Database Connection Issues

If the application fails to connect to the database:

1. Check that PostgreSQL is running:

```bash
docker-compose ps
```

2. Verify database credentials in `.env`

3. Check logs for connection errors:

```bash
docker-compose logs trezo-funk-app
```

### Port Already in Use

If port 8080 is already in use, change `SERVER_PORT` in your `.env` file and update the port mapping in `docker-compose.yml`.

### Container Won't Start

1. Check Docker is running: `docker ps`
2. Review container logs: `docker-compose logs`
3. Verify `.env` file exists and has correct values
4. Try rebuilding: `docker-compose build`
