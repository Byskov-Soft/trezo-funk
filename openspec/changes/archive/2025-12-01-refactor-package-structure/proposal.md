# Change: Refactor Package Structure

## Why

The codebase has grown organically, and the current package structure could benefit from better organization to improve maintainability and discoverability. API handlers are currently flat in `internal/server/api/` with many related files (e.g., process management endpoints), service packages have inconsistent organization, and some packages may be too large. A systematic review and refactoring of package structure will make the codebase easier to navigate and maintain.

## What Changes

- Review and reorganize API handlers in `internal/server/api/` - group related handlers into subdirectories (e.g., process management endpoints)
- Review service packages for consistent structure and naming conventions
- Verify database query file organization is optimal
- Identify and split any packages that are too large
- Ensure related functionality is grouped logically
- Document package structure and organization principles
- Maintain all existing functionality (no breaking changes)

## Impact

- Affected specs: `golang-application` (Project Structure requirement)
- Affected code:
  - `internal/server/api/` - potential subdirectory organization for related handlers
  - `internal/server/service/` - verify consistent structure across services
  - `internal/database/` - verify query file organization
  - Documentation updates for package organization principles
