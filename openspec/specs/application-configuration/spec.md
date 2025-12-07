# application-configuration Specification

## Purpose

TBD - created by archiving change add-environment-config. Update Purpose after archive.

## Requirements

### Requirement: Application Configuration Management

The project SHALL support environment-based configuration management for all runtime settings.

#### Scenario: Configuration loading

- **WHEN** application starts
- **THEN** environment variables are loaded and used for configuration
- **AND** fallback values are provided for non-critical settings

#### Scenario: Database connection configuration

- **WHEN** application connects to database
- **THEN** connection string is built from environment variables
- **AND** connection parameters are properly validated

#### Scenario: Server configuration

- **WHEN** HTTP server starts
- **THEN** port and host are configured from environment variables
- **AND** server binds to the specified address

### Requirement: Go Application Configuration

The Go application SHALL load configuration from environment variables using godotenv for development.

#### Scenario: Development environment loading

- **WHEN** application starts in development mode
- **THEN** .env file is loaded using godotenv
- **AND** environment variables from .env are available to the application

#### Scenario: Production environment loading

- **WHEN** application starts in production mode
- **THEN** environment variables are read directly from system environment
- **AND** .env file loading is skipped

#### Scenario: Configuration validation

- **WHEN** application loads configuration
- **THEN** required variables are checked for presence
- **AND** application exits with clear error if required variables are missing
- **AND** optional variables use default values when not provided

### Requirement: Database Configuration Variables

The application SHALL support PostgreSQL connection configuration via environment variables.

#### Scenario: Database connection variables

- **WHEN** database connection is configured
- **THEN** FUNK_DB_HOST variable specifies database host
- **AND** FUNK_DB_PORT variable specifies database port
- **AND** FUNK_DB_USER variable specifies database user
- **AND** FUNK_DB_PASSWORD variable specifies database password
- **AND** FUNK_DB_NAME variable specifies database name

#### Scenario: Connection pool configuration

- **WHEN** database connection pool is configured
- **THEN** FUNK_DB_MAX_CONNS variable specifies maximum connections (default 10)
- **AND** FUNK_DB_MIN_CONNS variable specifies minimum connections (default 2)
- **AND** FUNK_DB_MAX_IDLE_TIME variable specifies idle timeout (default 10m)

### Requirement: HTTP Server Configuration Variables

The application SHALL support HTTP server configuration via environment variables.

#### Scenario: Server binding configuration

- **WHEN** HTTP server is configured
- **THEN** SERVER_PORT variable specifies listening port (default 8080)
- **AND** SERVER_HOST variable specifies binding address (default 0.0.0.0)

#### Scenario: Server timeout configuration

- **WHEN** HTTP server timeouts are configured
- **THEN** SERVER_READ_TIMEOUT variable specifies read timeout (default 15s)
- **AND** SERVER_WRITE_TIMEOUT variable specifies write timeout (default 15s)
- **AND** SERVER_IDLE_TIMEOUT variable specifies idle timeout (default 60s)

### Requirement: API Key Configuration

The application SHALL support API key authentication through environment variables.

#### Scenario: API key loading

- **WHEN** application starts
- **THEN** `API_KEY` environment variable is read
- **AND** API key is stored in configuration
- **AND** API key is available to authentication middleware

#### Scenario: API key validation requirement

- **WHEN** `DISABLE_AUTH` is not set or is set to any value other than `"true"`
- **THEN** `API_KEY` environment variable is required
- **AND** configuration validation fails if `API_KEY` is empty
- **AND** configuration validation fails if `API_KEY` is shorter than 32 characters

#### Scenario: API key not required when auth disabled

- **WHEN** `DISABLE_AUTH` environment variable is set to `"true"`
- **THEN** `API_KEY` is not required
- **AND** configuration validation succeeds even if `API_KEY` is empty
- **AND** application starts successfully

#### Scenario: API key security

- **WHEN** API key is loaded from configuration
- **THEN** API key value is never logged
- **AND** API key is only used for authentication comparison
- **AND** API key is stored in memory only (not written to disk)

### Requirement: Authentication Disable Flag

The application SHALL support disabling authentication for testing purposes.

#### Scenario: Authentication enabled by default

- **WHEN** `DISABLE_AUTH` environment variable is not set
- **THEN** authentication is enabled
- **AND** API key validation is required on protected endpoints

#### Scenario: Explicit authentication disable

- **WHEN** `DISABLE_AUTH` environment variable is set to `"true"` (exact string, case-sensitive)
- **THEN** authentication is disabled
- **AND** all requests to protected endpoints are allowed without `Authorization` header
- **AND** API key validation is skipped

#### Scenario: Invalid disable values

- **WHEN** `DISABLE_AUTH` environment variable is set to any value other than `"true"` (e.g., `"True"`, `"1"`, `"yes"`)
- **THEN** authentication is enabled (not disabled)
- **AND** API key validation is required

#### Scenario: Warning on authentication disabled

- **WHEN** application starts with `DISABLE_AUTH=true`
- **THEN** warning message is logged indicating authentication is disabled
- **AND** warning states this should only be used for testing
- **AND** application continues startup normally

### Requirement: CORS Configuration

The application SHALL support CORS configuration for frontend integration.

#### Scenario: Default CORS configuration

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable is not set
- **THEN** CORS allows all origins (`*`)
- **AND** CORS allows methods: GET, POST, DELETE, OPTIONS
- **AND** CORS allows headers: Authorization, Content-Type
- **AND** CORS max age is set to 300 seconds

#### Scenario: Explicit CORS origins

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable is set (e.g., `"https://frontend.example.com"`)
- **THEN** CORS allows only specified origin
- **AND** CORS allows methods: GET, POST, DELETE, OPTIONS
- **AND** CORS allows headers: Authorization, Content-Type

#### Scenario: Multiple CORS origins

- **WHEN** `CORS_ALLOWED_ORIGINS` environment variable contains comma-separated origins (e.g., `"http://localhost:3000,https://frontend.example.com"`)
- **THEN** CORS allows all specified origins
- **AND** each origin is trimmed of whitespace
- **AND** CORS configuration is applied correctly

### Requirement: Process Restart Limit Configuration

The application SHALL support configuration of the maximum number of process restart attempts via server-level environment variable.

#### Scenario: MAX_PROCESS_TRY environment variable

- **WHEN** application starts
- **THEN** `MAX_PROCESS_TRY` environment variable is read from server configuration
- **AND** value is parsed as integer
- **AND** if not set, default value of 10 is used
- **AND** configuration value is available to scheduler service

#### Scenario: MAX_PROCESS_TRY validation

- **WHEN** `MAX_PROCESS_TRY` environment variable is set
- **THEN** value must be a valid positive integer
- **AND** if value is invalid (non-numeric, negative, zero), default value of 10 is used
- **AND** warning is logged if invalid value is provided

#### Scenario: MAX_PROCESS_TRY usage

- **WHEN** scheduler checks if process should be restarted
- **THEN** scheduler compares process `restart_count` against server `MAX_PROCESS_TRY` configuration value
- **AND** if `restart_count < MAX_PROCESS_TRY`, process is restarted
- **AND** if `restart_count >= MAX_PROCESS_TRY`, process restart is skipped
- **AND** same `MAX_PROCESS_TRY` limit applies to all long-running processes

#### Scenario: MAX_PROCESS_TRY documentation

- **WHEN** `.env-example` file is examined
- **THEN** `MAX_PROCESS_TRY` variable is documented with description
- **AND** default value is indicated
- **AND** usage context is explained (server-level configuration for all processes)

### Requirement: JWT Configuration

The application SHALL support JWT authentication configuration via environment variables.

#### Scenario: JWT_SECRET environment variable

- **WHEN** application starts
- **AND** JWT features are desired
- **THEN** `JWT_SECRET` environment variable must be set
- **AND** `JWT_SECRET` must be at least 32 characters long
- **AND** `JWT_SECRET` is used for signing and verifying JWT tokens

#### Scenario: JWT_SECRET validation

- **WHEN** `JWT_SECRET` environment variable is set
- **AND** value is shorter than 32 characters
- **THEN** application logs warning about insecure JWT secret
- **AND** application continues to start (JWT features will work but are insecure)

#### Scenario: JWT_SECRET not configured

- **WHEN** `JWT_SECRET` environment variable is not set or is empty
- **THEN** JWT features are disabled
- **AND** `/api/auth/login` endpoint returns 503 Service Unavailable
- **AND** application starts successfully (JWT is optional)

#### Scenario: JWT_SECRET security

- **WHEN** JWT_SECRET is loaded from configuration
- **THEN** JWT_SECRET value is never logged
- **AND** JWT_SECRET is only used for token signing and verification
- **AND** JWT_SECRET is stored in memory only (not written to disk)

#### Scenario: JWT_EXPIRATION environment variable

- **WHEN** application starts
- **AND** `JWT_EXPIRATION` environment variable is set
- **THEN** value is parsed as Go duration (e.g., `1h`, `24h`, `7d`)
- **AND** parsed duration is used for token expiration

#### Scenario: JWT_EXPIRATION default value

- **WHEN** `JWT_EXPIRATION` environment variable is not set
- **THEN** default value of `24h` is used for token expiration

#### Scenario: JWT_EXPIRATION validation

- **WHEN** `JWT_EXPIRATION` environment variable is set
- **AND** value is not a valid Go duration
- **THEN** default value of `24h` is used
- **AND** warning is logged about invalid expiration value
