## ADDED Requirements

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
