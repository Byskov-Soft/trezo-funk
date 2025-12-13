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

- `FUNK_DB_USER` - PostgreSQL username (required)
- `FUNK_DB_PASSWORD` - PostgreSQL password (required)
- `FUNK_DB_NAME` - PostgreSQL database name (required)

### Authentication Configuration

- `API_KEY` - API key for authentication (required unless `DISABLE_AUTH=true`, minimum 32 characters)

  - Generate with: `openssl rand -hex 32`
  - Example: `a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e1f2`
  - **Note**: API keys are used for management endpoints (deploy, process control, status, test). Function execution endpoints now use JWT authentication (see below).

- `JWT_SECRET` - Secret key for signing JWT tokens (optional, required for JWT authentication)

  - Generate with: `openssl rand -hex 32`
  - Must be at least 32 characters for security
  - Example: `a1b2c3d4e5f6g7h8i9j0k1l2m3n4o5p6q7r8s9t0u1v2w3x4y5z6a7b8c9d0e1f2`
  - **Note**: If not set, JWT authentication is disabled and function execution endpoints will return 503 Service Unavailable

- `JWT_EXPIRATION` - Token expiration duration (optional, default: `24h`)
  - Examples: `1h`, `24h`, `7d`, `30d`
  - Format: Go duration string (e.g., `1h30m` for 1 hour 30 minutes)

## Optional Variables

### Database Configuration

- `FUNK_DB_HOST` - PostgreSQL server hostname (default: `localhost`)
- `FUNK_DB_PORT` - PostgreSQL server port (default: `5432`)
- `FUNK_DB_MAX_CONNS` - Maximum connections in pool (default: `10`)
- `FUNK_DB_MIN_CONNS` - Minimum connections in pool (default: `2`)
- `FUNK_DB_MAX_IDLE_TIME` - Connection idle timeout (default: `10m`)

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
  - **Does NOT apply** to long-running processes (those with `META_TYPE=process`)
  - Examples: `30s`, `1m`, `5m`, `10m`
  - **Important**: Configure your HTTP client timeout to match or slightly exceed this value
    - If server timeout is `5m`, client should use `5m` or `6m` to avoid premature client-side timeouts

- `GO_ENV` - Environment identifier automatically passed to all functions (default: `development`)
  - Common values: `development`, `test`, `production`
  - This variable is inherited by all functions when they execute

### Function Execution Authentication

Function execution endpoints (`POST /api/funk/{function-name}`) use request-based authentication:

- **Function-to-function calls**: If `INTERNAL_KEY` header is provided (or `Authorization: Bearer <internal-key>`), the request is authenticated using internal keys
- **End-user calls**: If `INTERNAL_KEY` header is absent, the request requires JWT authentication via `Authorization: Bearer <jwt-token>` header
- **JWT Format**: JWT tokens are detected by structure (three dot-separated parts: `header.payload.signature`)
- **Breaking Change**: Function execution endpoints no longer accept API keys. Use JWT tokens for end-user calls or internal keys for function-to-function calls.

### Function-Specific Environment Variables

These environment variables can be set during function deployment to control function behavior:

#### Metadata Variables (META\_ prefix)

All metadata variables use the `META_` prefix to distinguish them from user-defined environment variables. These variables control function behavior and configuration:

- `META_TYPE` - Function type (required for all deployments)

  - **Required**: Yes - deployment fails if not provided
  - **Valid values**: `default`, `process`, `upload-handler`, `internal`
  - **Purpose**: Identifies the function type and determines its behavior
  - **Values**:
    - `default`: Regular on-demand functions (default type)
    - `process`: Long-running processes that start automatically and run continuously
    - `upload-handler`: Functions that handle file uploads via `/api/upload`
    - `internal`: Internal functions that can only be called by other functions using internal keys
  - **Internal Functions**: Functions with `META_TYPE=internal` can only be called by other functions using the `INTERNAL_KEY` header. They reject API keys and JWT tokens (returns 401 Unauthorized). Provides security isolation between user-facing functions and internal infrastructure functions.
  - **Authentication for Internal Functions**: Requires an `INTERNAL_KEY` header (or `Authorization: Bearer <internal-key>` header). Only locked keys (currently in use by running functions) are accepted. Returns 401 Unauthorized for missing keys, invalid keys, unlocked keys, or wrong authentication types.

- `META_RUN_METHOD` - Execution method for upload handlers (optional, upload handlers only)

  - **Valid values**: `sync`, `async`
  - **Default**: `sync` if not provided
  - **Purpose**: Controls whether upload handler execution waits for completion (sync) or returns immediately (async)
  - **Usage**: Only applicable to functions with `META_TYPE=upload-handler`

- `META_LOG_LEVEL` - Logging level for function execution (optional)

  - **Purpose**: Controls logging verbosity for function execution
  - **Usage**: Passed to functions/processes as an environment variable

- `META_LOG_PREFIX` - Logging prefix for function execution (optional)
  - **Purpose**: Adds a prefix to log messages from function execution
  - **Usage**: Passed to functions/processes as an environment variable

### Server-Provided Environment Variables (SRV\_ prefix)

The following environment variables are automatically injected into all function executions (both regular functions and long-running processes). All server-provided variables use the `SRV_` prefix to distinguish them from user-defined and metadata variables:

- `SRV_JSON_OUT` - Path to the output file where your function must write its JSON response

  - **Required**: Yes - your function must write its output to this file
  - **Format**: Absolute file path (e.g., `/tmp/trezo-funk/123-1234567890-abc123.json`)
  - **Purpose**: Specifies where functions must write their JSON output
  - **Note**: Writing to stdout or stderr will not work - the runner only reads from this file

- `SRV_INTERNAL_KEY` - A cryptographically secure 64-character hexadecimal key for function-to-function calls

  - Automatically generated and injected at execution time
  - Unique per execution (keys are pooled and reused after execution completes)
  - For regular functions: Key is released after execution completes
  - For long-running processes: Key remains available for the lifetime of the process
  - **Purpose**: Enables secure function-to-function calls without exposing management API keys
  - **Format**: 64-character hexadecimal string (e.g., `a1b2c3d4e5f6...`)
  - **Note**: Pool size is fixed at 50 keys (not configurable)
  - **Usage for Internal Functions**: When calling an internal function, provide this key in the `INTERNAL_KEY` HTTP header (not `SRV_INTERNAL_KEY`) or `Authorization: Bearer <SRV_INTERNAL_KEY>` header
  - **Important**: The HTTP header name is `INTERNAL_KEY` (not `SRV_INTERNAL_KEY`). The `SRV_` prefix is only for environment variable names.

- `SRV_PROTOCOL` - Server protocol for constructing function-to-function call URLs

  - **Default**: `"http"` (will support `"https"` when SSL is added)
  - **Purpose**: Enables functions to construct server URLs for function-to-function calls
  - **Usage**: Combine with `SRV_PORT` to build server URLs (host is always "localhost")

- `SRV_PORT` - Server listening port for constructing function-to-function call URLs
  - **Default**: `8080` (from `SERVER_PORT` config)
  - **Purpose**: Enables functions to construct server URLs for function-to-function calls
  - **Usage**: Combine with `SRV_PROTOCOL` to build server URLs (host is always "localhost")

**Constructing Server URLs:**

Functions and processes can construct server URLs using `SRV_PROTOCOL` and `SRV_PORT`:

- **Go Example:**

  ```go
  protocol := os.Getenv("SRV_PROTOCOL")
  port := os.Getenv("SRV_PORT")
  serverURL := fmt.Sprintf("%s://localhost:%s", protocol, port)
  ```

- **JavaScript/Node.js Example:**
  ```javascript
  const protocol = process.env.SRV_PROTOCOL;
  const port = process.env.SRV_PORT;
  const serverURL = `${protocol}://localhost:${port}`;
  ```

**Note:** The host is always "localhost" for function-to-function calls since functions/processes run in the same container/process as the server.

## Development vs Production

### Development

For local development, you typically only need to set:

- `FUNK_DB_USER`, `FUNK_DB_PASSWORD`, `FUNK_DB_NAME` (required)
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

## JWT Authentication and Auth Functions

### Login Function Contract

The server delegates authentication to a user-deployed "login" function. This function must be deployed with the name "login" and cannot be deployed as a long-running process (`META_TYPE=process` is blocked).

**Input Format** (server sends to function):

```json
{
  "data": {
    "username": "...",
    "password": "...",
    ...any additional fields
  }
}
```

**Success Response** (function must return):

```json
{
  "login": "success",
  "user_id": "user123",
  "claims": {
    "role": "admin",
    ...any custom claims
  }
}
```

**Failure Response** (function must return):

```json
{
  "login": "failure",
  "reason": "invalid credentials"
}
```

**Required Fields**:

- `login`: Must be `"success"` or `"failure"`
- `user_id`: Required on success. Embedded in the JWT `sub` claim
- `claims`: Optional. Custom claims embedded in the JWT payload
- `reason`: Optional on failure. Returned to the client

### Sign-Up Function Contract

The server delegates user registration to a user-deployed "sign-up" function. This function must be deployed with the name "sign-up" and cannot be deployed as a long-running process (`META_TYPE=process` is blocked).

**Input Format** (server sends to function):

```json
{
  "data": {
    "username": "...",
    "email": "...",
    ...any additional registration fields
  }
}
```

**Response Format:**

Unlike the login function, the sign-up function has **no response format restrictions**. Your function can return any valid JSON structure. The server will return your function's output directly to the client without validation or transformation.

**Example Responses:**

```json
{
  "success": true,
  "user_id": "newuser123",
  "message": "User registered successfully"
}
```

```json
{
  "id": "newuser123",
  "email": "user@example.com",
  "created_at": "2024-01-15T10:30:00Z"
}
```

**Important:** The only requirement is that the output must be valid JSON. The response format is completely flexible to accommodate different registration workflows.

### Migration from API Key to JWT

To migrate from API key authentication to JWT authentication for function execution:

1. **Deploy login function**: Create and deploy a function named "login" that validates credentials against your authentication backend (LDAP, OAuth, database, etc.)

2. **Deploy sign-up function** (optional): Create and deploy a function named "sign-up" that handles user registration. Unlike login, sign-up has no response format restrictions.

3. **Configure JWT**: Set `JWT_SECRET` and optionally `JWT_EXPIRATION` in your environment variables

4. **Update clients**:

   - Call `POST /api/auth/login` with credentials to get JWT token
   - Call `POST /api/auth/sign-up` with registration data (if sign-up function is deployed)
   - Use JWT token in `Authorization: Bearer <token>` header for function calls
   - Remove API key usage from function execution clients

5. **Function-to-function calls**: Continue using `INTERNAL_KEY` header (or `Authorization: Bearer <internal-key>`) for function-to-function calls

**Note**: Management endpoints (deploy, process control, status, test) continue to use API key authentication and are not affected by this change.
