# golang-application Specification Changes

## MODIFIED Requirements

### Requirement: Project Structure

The project SHALL follow standard Go project layout conventions.

#### Scenario: Directory structure

- **WHEN** project root is examined
- **THEN** cmd/server/ directory exists for application entry point
- **AND** internal/ directory exists for private application code
- **AND** internal/server/ exists for HTTP server logic
- **AND** internal/database/ exists for database connection logic
- **AND** internal/config/ exists for configuration management
- **AND** internal/server/router.go exists for route registration logic
- **AND** internal/server/api/ exists for HTTP API handler functions

#### Scenario: Entry point

- **WHEN** application is started
- **THEN** cmd/server/main.go is the entry point
- **AND** main.go initializes configuration, database, and HTTP server

#### Scenario: Route registration organization

- **WHEN** route registration code is examined
- **THEN** route registration logic is located in internal/server/router.go
- **AND** router.go imports the api package
- **AND** router.go registers routes by calling handler functions with server instance (e.g., `router.Get("/health", api.Health(s))`)

#### Scenario: Handler package organization

- **WHEN** handler code is examined
- **THEN** handlers are organized in internal/server/api/ package
- **AND** each HTTP handler is a function that takes `*server.Server` and returns `http.HandlerFunc`
- **AND** handler files are named after their endpoint (e.g., health.go for /health endpoint)
- **AND** each handler is in its own file (one handler per file)
- **AND** server.go contains only server lifecycle methods (New, Start, Shutdown)

## ADDED Requirements

### Requirement: Service Layer Organization

The application SHALL organize business logic services in a dedicated service directory, separate from the HTTP API layer.

#### Scenario: Service directory structure

- **WHEN** server directory structure is examined
- **THEN** internal/server/service/ directory exists
- **AND** business logic services are organized under internal/server/service/
- **AND** each service is in its own subdirectory (e.g., service/deployer/, service/runner/)

#### Scenario: Deployment service location

- **WHEN** deployment service code is examined
- **THEN** deployment service exists in internal/server/service/deployer/
- **AND** service provides deployment business logic separate from HTTP concerns

#### Scenario: Function runner service location

- **WHEN** function runner code is examined
- **THEN** function runner service exists in internal/server/service/runner/
- **AND** service provides function execution logic separate from HTTP concerns

## MODIFIED Requirements

### Requirement: Function Runner Component

The application SHALL provide a function runner component that encapsulates function execution logic, separating it from HTTP request handling concerns.

#### Scenario: Runner component structure

- **WHEN** function execution code is examined
- **THEN** a dedicated runner component exists in `internal/server/service/runner/`
- **AND** runner component provides a method to execute functions by name
- **AND** runner handles binary caching, environment variable setup, and process execution
- **AND** runner validates function output as JSON

#### Scenario: Runner handles binary caching

- **WHEN** runner executes a function
- **THEN** runner checks if binary file exists in cache
- **AND** if binary doesn't exist, runner retrieves it from database
- **AND** runner writes binary to filesystem cache if needed
- **AND** runner uses cached binary when available

#### Scenario: Runner handles environment variables

- **WHEN** runner executes a function
- **THEN** runner retrieves environment variables from database
- **AND** runner builds environment variable slice for process execution
- **AND** runner sets environment variables in execution context

#### Scenario: Runner validates JSON output

- **WHEN** function execution completes successfully
- **THEN** runner captures STDOUT output from binary
- **AND** runner attempts to parse output as JSON
- **AND** if parsing fails, runner returns an error indicating invalid output format
- **AND** if parsing succeeds, runner returns the parsed JSON data

#### Scenario: Runner error handling

- **WHEN** function execution fails or produces invalid output
- **THEN** runner returns structured errors
- **AND** errors can be mapped to appropriate HTTP status codes by handlers
- **AND** error details are preserved for logging and debugging
