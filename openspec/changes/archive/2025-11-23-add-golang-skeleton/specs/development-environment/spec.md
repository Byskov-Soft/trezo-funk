## MODIFIED Requirements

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

## ADDED Requirements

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
