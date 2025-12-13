## ADDED Requirements

### Requirement: API Package Organization

The application SHALL organize HTTP API handlers into subdirectories based on access level and purpose.

#### Scenario: Common utilities package

- **WHEN** HTTP handlers need shared utilities
- **THEN** common utilities (response formatting, error handling) are located in `internal/server/api/common/` package
- **AND** common package provides `RespondJSON`, `RespondSuccess`, and error handling functions
- **AND** all handler packages import from `trezo-funk/internal/server/api/common` to use shared utilities

#### Scenario: Public endpoints package

- **WHEN** HTTP handlers serve public endpoints (no authentication required)
- **THEN** public endpoint handlers are located in `internal/server/api/public/` package
- **AND** public package contains handlers for endpoints like health checks
- **AND** public endpoints are accessible without authentication

#### Scenario: User endpoints package

- **WHEN** HTTP handlers serve user-authenticated endpoints (JWT required)
- **THEN** user endpoint handlers are located in `internal/server/api/user/` package
- **AND** user package contains handlers for endpoints like authentication, function execution, and file uploads
- **AND** user endpoints require JWT authentication

#### Scenario: Admin endpoints package

- **WHEN** HTTP handlers serve admin-only endpoints (API key required)
- **THEN** admin endpoint handlers are located in `internal/server/api/admin/` package
- **AND** admin package contains handlers for endpoints like deployment, resource deletion, status, and process management
- **AND** admin endpoints require API key authentication

#### Scenario: Package import structure

- **WHEN** router or other code imports API handlers
- **THEN** imports use explicit package paths: `trezo-funk/internal/server/api/common`, `trezo-funk/internal/server/api/public`, `trezo-funk/internal/server/api/user`, `trezo-funk/internal/server/api/admin`
- **AND** each package name matches its directory name (common, public, user, admin)
- **AND** handler functions are accessed via their respective package names

#### Scenario: Test file organization

- **WHEN** test files exist for API handlers
- **THEN** test files are located alongside their corresponding source files in the same package directory
- **AND** test files use the same package name as their source files
- **AND** test files follow Go naming convention (`*_test.go`)

