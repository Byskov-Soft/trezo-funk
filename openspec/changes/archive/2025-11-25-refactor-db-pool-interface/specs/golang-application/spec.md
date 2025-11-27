## MODIFIED Requirements

### Requirement: Database Connection

The application SHALL establish a PostgreSQL connection pool using pgx.

#### Scenario: Connection pool initialization

- **WHEN** application starts
- **THEN** pgx connection pool is created with configured parameters
- **AND** connection pool has minimum 2 and maximum 10 connections
- **AND** connection health check is performed
- **AND** `DB` struct uses `DBPool` interface for pool abstraction

#### Scenario: Connection failure handling

- **WHEN** database connection fails
- **THEN** application retries with exponential backoff
- **AND** clear error message is logged
- **AND** application exits after max retries

#### Scenario: Graceful shutdown

- **WHEN** application receives shutdown signal
- **THEN** database connection pool is closed gracefully
- **AND** in-flight queries are allowed to complete


