# Production Configuration Recommendations

This document provides recommendations for configuring trezo-funk in production environments. For development, the default values are sufficient and most configuration can be omitted.

## Traffic Assumptions

These recommendations are based on the following traffic patterns:

- **Expected**: Up to 100 requests per minute (~1.67 requests/second)
- **Peak**: Up to 1,000 requests per minute (~16.7 requests/second)
- **Query pattern**: Each request results in 3 database queries

## Database Connection Pool Configuration

### Recommended Settings

For the expected traffic load (100 req/min with 3 queries each = ~5 queries/second):

```bash
# Connection pool settings
FUNK_DB_MAX_CONNS=10        # Maximum connections (sufficient for peak load)
FUNK_DB_MIN_CONNS=2         # Minimum connections (keeps pool warm)
FUNK_DB_MAX_IDLE_TIME=10m   # Idle timeout (default is fine)
```

### Calculation Rationale

- **Average query time**: 10-50ms (assume 20ms average)
- **Queries per second**: ~5 queries/sec (100 req/min × 3 queries)
- **Theoretical minimum**: 5 queries/sec × 0.02s = 0.1 connections
- **With headroom**: 2-3 connections minimum handles normal load
- **Peak capacity**: 10 connections handles bursts up to ~1k req/min

### For Higher Traffic

If you expect sustained traffic above 100 req/min:

```bash
# For 500-1000 req/min sustained
FUNK_DB_MAX_CONNS=20
FUNK_DB_MIN_CONNS=5
FUNK_DB_MAX_IDLE_TIME=10m
```

**Note**: PostgreSQL default `max_connections` is typically 100. Ensure your database server can handle the total connections from all application instances.

## HTTP Server Configuration

### Recommended Settings

```bash
# Server binding
SERVER_HOST=0.0.0.0          # Bind to all interfaces (or specific IP)
SERVER_PORT=8080             # Standard HTTP port (or your choice)

# Timeout settings
SERVER_READ_TIMEOUT=15s       # Request read timeout (sufficient for most requests)
SERVER_WRITE_TIMEOUT=15s      # Response write timeout (sufficient for most responses)
SERVER_IDLE_TIMEOUT=60s      # Keep-alive idle timeout (standard)
```

### Timeout Rationale

- **Read timeout (15s)**: Allows time for slow clients to send request body
- **Write timeout (15s)**: Allows time for slow clients to receive response
- **Idle timeout (60s)**: Standard keep-alive timeout, reduces connection churn

For API endpoints that may take longer (e.g., function execution), consider:

- Increasing timeouts to 30-60s if functions can take longer
- Or implementing async processing for long-running operations

## Authentication Configuration

### Required Settings

```bash
# Generate a secure API key (minimum 32 characters)
# Use: openssl rand -hex 32
API_KEY=<your-secure-api-key-here>

# NEVER disable authentication in production
DISABLE_AUTH=false

# Restrict CORS to your frontend domain(s)
CORS_ALLOWED_ORIGINS=https://your-frontend.com,https://admin.your-frontend.com
```

### Security Best Practices

1. **API Key Generation**: Use a cryptographically secure random generator

   ```bash
   openssl rand -hex 32
   ```

2. **CORS Configuration**:

   - Never use `*` in production
   - List specific allowed origins
   - Use HTTPS for all origins

3. **Environment Variables**:
   - Store secrets in a secure secret management system
   - Never commit API keys to version control
   - Rotate API keys periodically

## Database Configuration

### Connection Settings

```bash
# trezo-funk database (application database)
FUNK_DB_HOST=<your-database-host>
FUNK_DB_PORT=5432
FUNK_DB_USER=<database-user>
FUNK_DB_PASSWORD=<secure-password>
FUNK_DB_NAME=trezo_funk

# Data database (for functions - separate instance)
# Note: trezo-funk-app does not connect to this database
# Functions will connect to this database directly
DATA_DB_NAME=<function-database-name>
DATA_DB_USER=<function-database-user>
DATA_DB_PASSWORD=<secure-password>
DATA_DB_PORT=5432
```

### Database Server Recommendations

1. **Connection Limits**: Ensure PostgreSQL `max_connections` is set appropriately

   - Default: 100 connections
   - For multiple app instances: `max_connections = (FUNK_DB_MAX_CONNS × instances) + overhead`
   - Recommended: Set to at least `(FUNK_DB_MAX_CONNS × instances) + 20`

2. **Connection Pooling**: Consider using PgBouncer or similar for:

   - Better connection management
   - Reduced connection overhead
   - Support for more application instances

3. **Monitoring**: Monitor database connection usage
   - Track active connections
   - Alert on connection pool exhaustion
   - Monitor query performance

## Environment Configuration

```bash
# Environment identifier passed to functions
GO_ENV=production
```

## Complete Production Example

```bash
# Database Configuration
FUNK_DB_HOST=db.example.com
FUNK_DB_PORT=5432
FUNK_DB_USER=trezo_funk_user
FUNK_DB_PASSWORD=<secure-password>
FUNK_DB_NAME=trezo_funk

# Connection Pool (for 100-1000 req/min)
FUNK_DB_MAX_CONNS=10
FUNK_DB_MIN_CONNS=2
FUNK_DB_MAX_IDLE_TIME=10m

# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=15s
SERVER_WRITE_TIMEOUT=15s
SERVER_IDLE_TIMEOUT=60s

# Authentication
API_KEY=<generated-with-openssl-rand-hex-32>
DISABLE_AUTH=false
CORS_ALLOWED_ORIGINS=https://app.example.com

# Environment
GO_ENV=production

# Data Database (for functions)
DATA_DB_NAME=trezo_data
DATA_DB_USER=trezo_data_user
DATA_DB_PASSWORD=<secure-password>
DATA_DB_PORT=5432
```

## Monitoring Recommendations

1. **Database Connections**: Monitor active connection count vs. pool limits
2. **Query Performance**: Track slow queries (>100ms)
3. **Request Latency**: Monitor P50, P95, P99 response times
4. **Error Rates**: Track 4xx and 5xx response rates
5. **Connection Pool Exhaustion**: Alert if connections approach FUNK_DB_MAX_CONNS

## Scaling Considerations

### Horizontal Scaling

When running multiple application instances:

1. **Database Connections**: Total connections = `FUNK_DB_MAX_CONNS × instances`

   - Ensure PostgreSQL `max_connections` accommodates this
   - Consider connection pooling (PgBouncer) for better efficiency

2. **Load Balancing**: Use a load balancer with:

   - Health checks on `/health` endpoint
   - Session affinity if needed (typically not required for stateless API)

3. **Resource Allocation**: Per instance:
   - CPU: 1-2 cores (Go is efficient)
   - Memory: 512MB-1GB (depends on function execution)
   - Database connections: As configured in FUNK_DB_MAX_CONNS

### Vertical Scaling

For single-instance deployments expecting higher traffic:

1. Increase `FUNK_DB_MAX_CONNS` proportionally to traffic
2. Monitor CPU and memory usage
3. Consider connection pooling if hitting PostgreSQL limits

## Troubleshooting

### High Connection Usage

If you see connection pool exhaustion:

1. Check for connection leaks (connections not being returned to pool)
2. Increase `FUNK_DB_MAX_CONNS` if traffic has grown
3. Consider reducing `FUNK_DB_MIN_CONNS` if idle connections are an issue
4. Review slow queries that hold connections longer

### Slow Response Times

1. Check database query performance
2. Review `SERVER_READ_TIMEOUT` and `SERVER_WRITE_TIMEOUT` settings
3. Monitor function execution times
4. Check network latency between app and database

### Authentication Issues

1. Verify `API_KEY` is set correctly (minimum 32 characters)
2. Check `DISABLE_AUTH` is not set to `"true"` (should be `false` or unset)
3. Verify CORS configuration if requests are blocked
