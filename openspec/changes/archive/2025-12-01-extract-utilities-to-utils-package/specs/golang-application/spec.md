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

