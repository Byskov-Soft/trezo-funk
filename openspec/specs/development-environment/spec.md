# development-environment Specification

## Purpose

TBD - created by archiving change add-environment-config. Update Purpose after archive.

## Requirements

### Requirement: Environment Configuration Template

The project SHALL provide a .env-example file that contains all required environment variables for local development.

#### Scenario: Template availability

- **WHEN** developer clones the repository
- **THEN** .env-example file exists with all necessary variables
- **AND** file contains clear comments explaining each variable

#### Scenario: Database configuration

- **WHEN** developer examines .env-example
- **THEN** database connection variables are present (FUNK_DB_HOST, FUNK_DB_PORT, FUNK_DB_USER, FUNK_DB_PASSWORD, FUNK_DB_NAME)
- **AND** values are appropriate for local development with docker-compose

#### Scenario: Application configuration

- **WHEN** developer reviews .env-example
- **THEN** application-specific environment variables are included
- **AND** variables cover server port, logging levels, and other runtime settings

#### Scenario: Go application variables

- **WHEN** developer examines .env-example
- **THEN** SERVER_PORT and SERVER_HOST variables are present
- **AND** database connection pool variables are documented (FUNK_DB_MAX_CONNS, FUNK_DB_MIN_CONNS, FUNK_DB_MAX_IDLE_TIME)
- **AND** server timeout variables are documented (SERVER_READ_TIMEOUT, SERVER_WRITE_TIMEOUT, SERVER_IDLE_TIMEOUT)

### Requirement: Local Development Environment File

The project SHALL provide a .env file for local development that is excluded from version control.

#### Scenario: Environment file creation

- **WHEN** developer sets up local development
- **THEN** .env file exists with development-appropriate values
- **AND** file is a copy of .env-example with customized values

#### Scenario: Version control exclusion

- **WHEN** .gitignore is checked
- **THEN** .env file is listed in .gitignore
- **AND** .env file is not tracked by version control

### Requirement: Environment Variable Usage

The Go application SHALL read configuration from environment variables rather than hardcoded values.

#### Scenario: Database connection

- **WHEN** application starts
- **THEN** database connection parameters are read from environment variables
- **AND** application can connect to PostgreSQL using configured values

#### Scenario: Application startup

- **WHEN** application initializes
- **THEN** all required environment variables are accessible
- **AND** application provides clear error messages for missing variables

### Requirement: Docker Compose PostgreSQL Configuration

The project SHALL provide a docker-compose.yml file that runs PostgreSQL 18 in a container with the name prefix "trezo-funk-".

#### Scenario: Start PostgreSQL container

- **WHEN** developer runs `docker-compose up`
- **THEN** PostgreSQL 18 container starts with name prefix "trezo-funk-"
- **AND** container is accessible on localhost port 5432

#### Scenario: Persistent data storage

- **WHEN** PostgreSQL container is restarted
- **THEN** database data persists across restarts
- **AND** no data loss occurs

#### Scenario: Environment configuration

- **WHEN** container starts
- **THEN** appropriate PostgreSQL environment variables are set
- **AND** database is ready for connections within reasonable time

#### Scenario: Container naming convention

- **WHEN** container is running
- **THEN** container name follows "trezo-funk-" prefix pattern
- **AND** name is easily identifiable in Docker listings

### Requirement: Docker Compose Go Service

The docker-compose.yml SHALL include a service for the Go application.

#### Scenario: Go service definition

- **WHEN** docker-compose.yml is examined
- **THEN** trezo-funk-app service is defined
- **AND** service uses Dockerfile for building Go application
- **AND** service depends on trezo-funk-postgres service

#### Scenario: Service configuration

- **WHEN** Go service is configured
- **THEN** port 8080 is exposed and mapped to host
- **AND** environment variables are passed from .env file
- **AND** source code is mounted as volume for development

#### Scenario: Service health check

- **WHEN** Go service health check is configured
- **THEN** health check calls /health endpoint
- **AND** service is marked healthy when endpoint returns 200
- **AND** health check retries with appropriate interval

### Requirement: Go Development Dockerfile

The project SHALL provide a Dockerfile for building the Go application.

#### Scenario: Multi-stage build

- **WHEN** Dockerfile is examined
- **THEN** multi-stage build is used (builder and runtime stages)
- **AND** builder stage uses golang:1.25 base image
- **AND** runtime stage uses minimal base image (alpine or distroless)

#### Scenario: Development mode

- **WHEN** Dockerfile is used for development
- **THEN** air or similar tool enables hot reload
- **AND** source code changes trigger automatic rebuild
- **AND** delve debugger is available for debugging

#### Scenario: Dependency caching

- **WHEN** Docker image is built
- **THEN** go.mod and go.sum are copied first
- **AND** dependencies are downloaded before copying source code
- **AND** Docker layer caching optimizes rebuild time

### Requirement: Taskfile for Development Workflows

The project SHALL provide a Taskfile.yml that defines common development tasks for building, running, and managing Docker services.

#### Scenario: Build task availability

- **WHEN** developer runs `task build`
- **THEN** Go server binary is compiled from `./cmd/server`
- **AND** binary is created in the project root or specified output location

#### Scenario: Local run task

- **WHEN** developer runs `task run`
- **THEN** Go server is built and executed locally using `go run`
- **AND** server starts with configuration from environment variables
- **AND** server is accessible on configured port

#### Scenario: Full docker-compose stack

- **WHEN** developer runs `task up`
- **THEN** all services in docker-compose.yml are started
- **AND** both PostgreSQL and application services are running
- **AND** services are accessible on their configured ports

#### Scenario: Docker-compose shutdown

- **WHEN** developer runs `task down`
- **THEN** all docker-compose services are stopped
- **AND** containers are removed

#### Scenario: PostgreSQL-only service

- **WHEN** developer runs `task pg:up`
- **THEN** only the trezo-funk-postgres service from docker-compose.yml is started
- **AND** PostgreSQL is accessible on localhost port 5432
- **AND** application service is not started

#### Scenario: PostgreSQL service shutdown

- **WHEN** developer runs `task pg:down`
- **THEN** only the PostgreSQL service is stopped
- **AND** other services remain unaffected if running

#### Scenario: Task discovery

- **WHEN** developer runs `task --list` or `task`
- **THEN** all available tasks are displayed with descriptions
- **AND** task names are clear and self-documenting

### Requirement: Binary Validator Command

The system SHALL provide a standalone command-line tool for validating binary compatibility with trezo-funk before deployment.

#### Scenario: Validate binary from command line

- **WHEN** developer runs `go run ./cmd/validate <binary-path>`
- **THEN** command reads binary file from filesystem
- **AND** command uses `internal/binary.CheckBinary()` for validation
- **AND** command outputs validation results (errors, warnings)
- **AND** command exits with code 0 if binary is valid
- **AND** command exits with non-zero code if binary has errors

#### Scenario: Taskfile integration

- **WHEN** developer runs `task validate <binary-path>`
- **THEN** Taskfile executes validator using `go run`
- **AND** no build artifacts are created
- **AND** validation results are displayed

#### Scenario: Validation checks

- **WHEN** validator checks a binary
- **THEN** validator checks for static linking (no dynamic dependencies)
- **AND** validator checks for Linux AMD64 architecture
- **AND** validator checks for valid ELF format
- **AND** validator checks for executable permissions
- **AND** validator reports any missing interpreters or libraries
- **AND** validator provides clear error messages for incompatible binaries

#### Scenario: Import access

- **WHEN** validator command imports from `internal/binary` package
- **THEN** import succeeds without errors
- **AND** validator can use `CheckBinary()` function
- **AND** validator can use `BinaryCheckResult` type
