## MODIFIED Requirements

### Requirement: Project Structure

The project SHALL follow standard Go project layout conventions.

#### Scenario: Directory structure

- **WHEN** project root is examined
- **THEN** cmd/server/ directory exists for application entry point
- **AND** internal/ directory exists for private application code
- **AND** internal/server/ exists for HTTP server logic
- **AND** internal/database/ exists for database connection logic and query operations
- **AND** internal/config/ exists for configuration management
- **AND** internal/utils/ exists for shared utility functions
- **AND** internal/server/router.go exists for route registration logic
- **AND** internal/server/api/ exists for HTTP handler functions

#### Scenario: API handler organization

- **WHEN** API handler structure is examined
- **THEN** core HTTP handlers (deploy, funk, health, test, resource_delete, status) are in `internal/server/api/` root directory
- **AND** related handlers are grouped into subdirectories when they form a cohesive domain
- **AND** process management handlers (start, stop, enable, disable) are grouped in `internal/server/api/process/` subdirectory
- **AND** shared utility files (response, errors, status) remain in `internal/server/api/` root as they are used across handlers
- **AND** handler organization follows Go best practices for package structure

#### Scenario: Service package organization

- **WHEN** service packages are examined
- **THEN** each service is in its own subdirectory under `internal/server/service/`
- **AND** service directory names match service names consistently
- **AND** service packages follow consistent organization patterns
- **AND** multi-file services organize code logically (main service file, helper files when needed)

#### Scenario: Database query organization

- **WHEN** database query layer is examined
- **THEN** each query operation is in its own file with `query-` prefix in `internal/database/` package
- **AND** query interfaces are organized in `interfaces.go`
- **AND** shared types are organized in `types.go`
- **AND** query methods are receivers on `*database.DB`

#### Scenario: Utils package organization

- **WHEN** internal/utils/ package is examined
- **THEN** package contains pure utility functions with no business logic
- **AND** package has no dependencies on other internal packages (except possibly config)
- **AND** utilities are organized into focused files by domain:
  - **AND** paths.go contains file path generation and resolution utilities
  - **AND** id.go contains unique ID generation utilities
  - **AND** files.go contains file cleanup and filesystem utilities
  - **AND** http.go contains HTTP response formatting utilities
  - **AND** env.go contains environment variable manipulation utilities
  - **AND** json.go contains JSON validation utilities
- **AND** all utility functions are well-documented and tested
- **AND** utilities follow Go best practices for utility packages

#### Scenario: Utility function extraction

- **WHEN** utility functions are examined
- **THEN** file path generation utilities are in internal/utils/paths.go
- **AND** unique ID generation utilities are in internal/utils/id.go
- **AND** file cleanup utilities are in internal/utils/files.go
- **AND** error response formatting utilities are in internal/utils/http.go
- **AND** environment variable manipulation utilities are in internal/utils/env.go
- **AND** service packages and API handlers import utilities from utils package
- **AND** no utility functions remain duplicated across packages

