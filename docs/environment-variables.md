# Environment Variables

This project uses environment variables for configuration, particularly for PostgreSQL database connection settings.

## Setup

1. Copy the example environment file:

   ```bash
   cp .env-example .env
   ```

2. Review and modify the values in `.env` as needed for your local development environment.

## Environment Variables

### Database Configuration

- `DB_HOST` - PostgreSQL server hostname (default: localhost)
- `DB_PORT` - PostgreSQL server port (default: 5432)
- `DB_USER` - PostgreSQL username (required)
- `DB_PASSWORD` - PostgreSQL password (required)
- `DB_NAME` - PostgreSQL database name (required)
- `DB_MAX_CONNS` - Maximum connections in pool (default: 10)
- `DB_MIN_CONNS` - Minimum connections in pool (default: 2)
- `DB_MAX_IDLE_TIME` - Connection idle timeout (default: 10m)

### HTTP Server Configuration

- `SERVER_HOST` - Server binding address (default: 0.0.0.0)
- `SERVER_PORT` - Server listening port (default: 8080)
- `SERVER_READ_TIMEOUT` - Request read timeout (default: 15s)
- `SERVER_WRITE_TIMEOUT` - Response write timeout (default: 15s)
- `SERVER_IDLE_TIMEOUT` - Keep-alive idle timeout (default: 60s)

### Authentication Configuration

- `API_KEY` - API key for authentication (required unless DISABLE_AUTH=true, minimum 32 characters)
  - Generate with: `openssl rand -hex 32`
  - Example: `a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e1f2`
- `DISABLE_AUTH` - Disable authentication for testing (default: false)
  - Only accepts exact string `"true"` (case-sensitive)
  - **WARNING**: Never use in production
- `CORS_ALLOWED_ORIGINS` - Comma-separated list of allowed CORS origins (default: \*)
  - Development: `*` (allow all)
  - Production: `https://your-frontend.com`
  - Multiple: `https://app.example.com,https://admin.example.com`

### Function Execution Configuration

- `GO_ENV` - Environment identifier automatically passed to all functions (default: development)
  - Common values: `development`, `test`, `production`
  - This variable is inherited by all functions when they execute
  - Set in `.env` for local development, or via Docker Compose environment variables

## Usage

The `.env` file is automatically loaded by applications that support environment variable loading. Make sure to:

- Never commit the `.env` file to version control (it's already in `.gitignore`)
- Use `.env-example` as a template for new environment setups
- Update values according to your local PostgreSQL configuration

## Docker Compose Integration

When using Docker Compose for local development, these environment variables should match the PostgreSQL container configuration defined in `docker-compose.yml`.
