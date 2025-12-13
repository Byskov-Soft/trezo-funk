# Change: Refactor API Package Structure

## Why

The API package currently contains all handlers in a flat structure, making it difficult to distinguish between public, user-authenticated, and admin-only endpoints. Organizing handlers into subdirectories by access level (common, public, user, admin) will improve code organization, make the API structure clearer, and facilitate future maintenance and access control management.

## What Changes

- **BREAKING**: Move `response.go` and `errors.go` to `internal/server/api/common/` (shared utilities)
- **BREAKING**: Move `auth.go`, `funk.go`, and `upload.go` to `internal/server/api/user/` (user-authenticated endpoints)
- **BREAKING**: Move `health.go` to `internal/server/api/public/` (public endpoints)
- **BREAKING**: Move `deploy.go`, `resource_delete.go`, `status.go`, and `process/` directory to `internal/server/api/admin/` (admin-only endpoints)
- **BREAKING**: Move all corresponding test files alongside their source files
- **BREAKING**: Update all import statements in `router.go` and other files that reference the api package
- **BREAKING**: Update package declarations in moved files to reflect new package names

## Impact

- Affected specs: `http-api` (package structure and import paths)
- Affected code:
  - `internal/server/api/*` (all handler files and tests)
  - `internal/server/router.go` (import paths and handler references)
  - Any other files importing from `internal/server/api` package
- Breaking changes: All import paths to the api package will change
