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
- **AND** internal/server/handlers/ exists for HTTP handler functions

#### Scenario: Entry point
- **WHEN** application is started
- **THEN** cmd/server/main.go is the entry point
- **AND** main.go initializes configuration, database, and HTTP server

#### Scenario: Route registration organization
- **WHEN** route registration code is examined
- **THEN** route registration logic is located in internal/server/router.go
- **AND** router.go imports the handlers package
- **AND** router.go registers routes by calling handler functions with server instance (e.g., `router.Get("/health", handlers.Health(s))`)

#### Scenario: Handler package organization
- **WHEN** handler code is examined
- **THEN** handlers are organized in internal/server/handlers/ package
- **AND** each HTTP handler is a function that takes `*server.Server` and returns `http.HandlerFunc`
- **AND** handler files are named after their endpoint (e.g., health.go for /health endpoint)
- **AND** each handler is in its own file (one handler per file)
- **AND** server.go contains only server lifecycle methods (New, Start, Shutdown)

