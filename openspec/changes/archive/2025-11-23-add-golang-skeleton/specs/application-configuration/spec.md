## ADDED Requirements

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
