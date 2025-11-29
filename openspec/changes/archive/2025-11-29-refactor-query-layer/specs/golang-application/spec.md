# golang-application Spec Delta

## MODIFIED Requirements

### Requirement: Project Structure

The project SHALL follow standard Go project layout conventions.

#### Scenario: Directory structure

- **WHEN** project root is examined
- **THEN** cmd/server/ directory exists for application entry point
- **AND** internal/ directory exists for private application code
- **AND** internal/server/ exists for HTTP server logic
- **AND** internal/database/ exists for database connection logic
- **AND** internal/database/query/ exists for database query operations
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

## ADDED Requirements

### Requirement: Database Query Layer Organization

The application SHALL organize database query operations in a dedicated query sub-package with one query per file.

#### Scenario: Query package structure

- **WHEN** database query code is examined
- **THEN** `internal/database/query/` package exists
- **AND** each database query operation is in its own file with `query-` prefix
- **AND** `query-upsert.go` contains UpsertFunction implementation and FunctionUpserter interface
- **AND** `query-metadata.go` contains GetFunctionMetadata implementation and FunctionMetadataGetter interface
- **AND** `query-binary.go` contains GetFunctionBinary implementation and FunctionBinaryGetter interface
- **AND** `query-envvars.go` contains GetFunctionEnvVars implementation and FunctionEnvVarsGetter interface
- **AND** `query-delete.go` contains DeleteFunction implementation and FunctionDeleter interface

#### Scenario: Query shared types organization

- **WHEN** query shared types are examined
- **THEN** `types.go` contains shared result types (FunctionResult, FunctionMetadata)
- **AND** `interfaces.go` contains composite interfaces (FunctionRepository)
- **AND** all query methods are receivers on `*database.DB` from parent package

#### Scenario: Query layer imports

- **WHEN** service layer imports are examined
- **THEN** services import `trezo-funk/internal/database/query` for query-specific types
- **AND** services import `trezo-funk/internal/database` for DB connection type
- **AND** query interfaces (FunctionUpserter, FunctionRepository, etc.) are imported from query package
- **AND** query result types (FunctionResult, FunctionMetadata) are imported from query package

#### Scenario: Query method receivers

- **WHEN** query method implementations are examined
- **THEN** all query methods are defined as receivers on `*database.DB`
- **AND** query files import parent database package to access DB type
- **AND** no new database wrapper types are introduced

