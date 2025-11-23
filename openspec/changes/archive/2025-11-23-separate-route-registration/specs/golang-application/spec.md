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

#### Scenario: Entry point

- **WHEN** application is started
- **THEN** cmd/server/main.go is the entry point
- **AND** main.go initializes configuration, database, and HTTP server

#### Scenario: Route registration organization

- **WHEN** route registration code is examined
- **THEN** route registration logic is located in internal/server/router.go
- **AND** router.go provides a function to register all HTTP routes
- **AND** handler methods remain in server.go or appropriate handler files
