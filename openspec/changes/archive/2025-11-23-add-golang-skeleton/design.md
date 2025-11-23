# Design: Golang Application Skeleton

## Context

Setting up the initial Go application structure for trezo-funk, a serverless function execution framework. The application will use Chi for HTTP routing and pgx for PostgreSQL connectivity. This is the foundational layer upon which dynamic function execution will be built.

## Goals / Non-Goals

### Goals

- Establish standard Go project structure following best practices
- Set up HTTP server with Chi router for clean, composable routing
- Configure PostgreSQL connection pool with pgx for optimal performance
- Implement configuration management via environment variables
- Provide Docker integration for local development
- Create a minimal, working hello-world endpoint

### Non-Goals

- Implementing actual function execution logic (future work)
- Database schema creation or migrations (future work)
- Authentication/authorization (future work)
- Production deployment configuration (future work)

## Decisions

### Project Structure

**Decision**: Use standard Go project layout with `cmd/` and `internal/` directories.

**Rationale**:

- `cmd/server/main.go` - Clear entry point for the application
- `internal/` - Standard Go convention for application-specific code (organizational, not about preventing imports since this is a server, not a library)
- `internal/server` - HTTP server setup and routing
- `internal/database` - Database connection management
- `internal/config` - Configuration loading and validation

**Alternatives considered**:

- Flat structure: Too messy as project grows
- `pkg/` for shared code: Not needed yet, can add later when needed

### HTTP Router: Chi

**Decision**: Use Chi v5 for HTTP routing.

**Rationale**:

- Lightweight, idiomatic Go (uses standard `net/http`)
- Excellent middleware support
- Clean, composable routing
- Good performance characteristics
- Well-maintained and widely adopted

**Alternatives considered**:

- Gorilla Mux: Less actively maintained
- Gin: More opinionated, heavier framework
- Standard library only: Too low-level for our needs

### Database Driver: pgx

**Decision**: Use pgx v5 for PostgreSQL connectivity.

**Rationale**:

- Pure Go implementation, no CGO dependencies
- Best performance among Go PostgreSQL drivers
- Rich feature set (prepared statements, connection pooling, COPY support)
- Excellent type support and null handling
- Active development and maintenance

**Alternatives considered**:

- lib/pq: Less performant, maintenance mode
- database/sql with pgx driver: pgx standalone is more powerful
- GORM: Too heavy for our use case, we need low-level control

### Configuration Management

**Decision**: Use environment variables with godotenv for local development.

**Rationale**:

- Follows 12-factor app principles
- Simple, no external dependencies for production
- godotenv provides convenient .env file loading for development
- Easy to override in different environments

**Alternatives considered**:

- Configuration files (YAML/JSON): Less flexible for deployment
- Viper: Overkill for our simple needs

### Go Version

**Decision**: Use Go 1.25 as specified.

**Rationale**:

- User requirement
- Latest features and performance improvements
- Modern toolchain

## Technical Details

### Database Connection Pool

```
- Min connections: 2
- Max connections: 10 (configurable via env)
- Connection timeout: 5s
- Idle timeout: 10m
- Health check interval: 1m
```

### HTTP Server Configuration

```
- Default port: 8080 (configurable)
- Read timeout: 15s
- Write timeout: 15s
- Idle timeout: 60s
- Graceful shutdown timeout: 30s
```

### Middleware Stack

1. Logger - Request/response logging
2. Recoverer - Panic recovery
3. RequestID - Request tracking
4. RealIP - Client IP detection

### Hello-World Endpoint

```
GET /health
Response: 200 OK
{
  "status": "healthy",
  "database": "connected"
}
```

## Risks / Trade-offs

### Risk: Database connection failures on startup

**Mitigation**: Implement retry logic with exponential backoff, fail fast after max retries with clear error messages.

### Risk: Go 1.25 compatibility issues

**Mitigation**: Go 1.25 is stable and well-supported. Dependencies (Chi, pgx) are actively maintained and compatible.

### Trade-off: Simple vs. Complex structure

**Decision**: Start simple, add complexity only when needed.
**Rationale**: Easier to understand and maintain. Can refactor as requirements grow.

## Migration Plan

### Setup Steps

1. Initialize Go module
2. Install dependencies
3. Create directory structure
4. Implement configuration loading
5. Set up database connection
6. Create HTTP server with Chi
7. Add hello-world endpoint
8. Update docker-compose.yml
9. Test end-to-end

### Rollback

If issues arise, simply remove the Go code and revert docker-compose.yml changes. No database changes are made in this phase.

## Open Questions

None - requirements are clear and straightforward.
