# Environment Variables

This project uses environment variables for configuration. Most settings have sensible defaults suitable for development.

## Quick Start

1. Copy the example environment file:

   ```bash
   cp .env-example .env
   ```

2. Set the required variables (see below)

3. For production, see [Production Configuration Recommendations](./production-configuration.md)

## Required Variables

### Database Configuration

- `DB_USER` - PostgreSQL username (required)
- `DB_PASSWORD` - PostgreSQL password (required)
- `DB_NAME` - PostgreSQL database name (required)

### Authentication Configuration

- `API_KEY` - API key for authentication (required unless `DISABLE_AUTH=true`, minimum 32 characters)
  - Generate with: `openssl rand -hex 32`
  - Example: `a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e1f2`

## Optional Variables

### Database Configuration

- `DB_HOST` - PostgreSQL server hostname (default: `localhost`)
- `DB_PORT` - PostgreSQL server port (default: `5432`)
- `DB_MAX_CONNS` - Maximum connections in pool (default: `10`)
- `DB_MIN_CONNS` - Minimum connections in pool (default: `2`)
- `DB_MAX_IDLE_TIME` - Connection idle timeout (default: `10m`)

### Data Database Configuration

- `DATA_DB_NAME` - Data database name for functions (default: not set)
- `DATA_DB_USER` - Data database user (default: not set)
- `DATA_DB_PASSWORD` - Data database password (default: not set)
- `DATA_DB_PORT` - Data database port (default: `5432`)

**Note**: The data database is for functions to use. `trezo-funk-app` does not connect to it.

### HTTP Server Configuration

- `SERVER_HOST` - Server binding address (default: `0.0.0.0`)
- `SERVER_PORT` - Server listening port (default: `8080`)
- `SERVER_READ_TIMEOUT` - Request read timeout (default: `15s`)
- `SERVER_WRITE_TIMEOUT` - Response write timeout (default: `15s`)
- `SERVER_IDLE_TIMEOUT` - Keep-alive idle timeout (default: `60s`)

### Authentication Configuration

- `DISABLE_AUTH` - Disable authentication for testing (default: `false`)
  - Only accepts exact string `"true"` (case-sensitive)
  - **WARNING**: Never use in production
- `CORS_ALLOWED_ORIGINS` - Comma-separated list of allowed CORS origins (default: `*`)
  - Development: `*` (allow all)
  - Production: `https://your-frontend.com`
  - Multiple: `https://app.example.com,https://admin.example.com`

### Function Execution Configuration

- `FUNCTION_EXECUTION_TIMEOUT` - Maximum execution time for regular function executions (default: `30s`)

  - Functions that exceed this timeout are automatically terminated (SIGKILL)
  - Only applies to regular function executions via `/api/funk/{function-name}`
  - **Does NOT apply** to long-running processes (those with `PROCESS=true`)
  - Examples: `30s`, `1m`, `5m`, `10m`
  - **Important**: Configure your HTTP client timeout to match or slightly exceed this value
    - If server timeout is `5m`, client should use `5m` or `6m` to avoid premature client-side timeouts

- `GO_ENV` - Environment identifier automatically passed to all functions (default: `development`)
  - Common values: `development`, `test`, `production`
  - This variable is inherited by all functions when they execute

## Development vs Production

### Development

For local development, you typically only need to set:

- `DB_USER`, `DB_PASSWORD`, `DB_NAME` (required)
- `API_KEY` (required unless `DISABLE_AUTH=true`)
- `DATA_DB_*` variables if using the data database

All other variables have sensible defaults that work well for development.

### Production

For production deployments, see [Production Configuration Recommendations](./production-configuration.md) for:

- Connection pool sizing based on traffic
- Security best practices
- Monitoring recommendations
- Scaling considerations

## Usage

The `.env` file is automatically loaded by the application in development. Make sure to:

- Never commit the `.env` file to version control (it's already in `.gitignore`)
- Use `.env-example` as a template for new environment setups
- Store production secrets in a secure secret management system

## Docker Compose Integration

When using Docker Compose for local development, the environment variables in `.env` are automatically used by `docker-compose.yml`. The compose file uses sensible defaults for optional variables.
