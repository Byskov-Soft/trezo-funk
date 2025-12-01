# Change: Extract Utilities to Utils Package

## Why

Utility functions are currently scattered across different packages (runner service, deleter service, API handlers), making them harder to discover, reuse, and maintain. Centralizing these utilities in a dedicated `internal/utils/` package will improve code organization, reduce duplication, and make the codebase more maintainable.

## What Changes

- Extract file path generation utilities from runner service to `internal/utils/paths.go`
- Extract unique ID generation from runner service to `internal/utils/id.go`
- Extract file cleanup utilities from runner and deleter services to `internal/utils/files.go`
- Extract error response formatting utilities from API handlers to `internal/utils/http.go`
- Extract environment variable manipulation utilities from runner service to `internal/utils/env.go`
- Update all imports across the codebase to use the new utils package
- Ensure no functionality is lost during extraction
- Maintain or improve test coverage for extracted utilities

## Impact

- Affected specs: golang-application
- Affected code:
  - `internal/server/service/runner/runner.go` - file path generation, unique ID, file cleanup, env var utilities
  - `internal/server/service/deleter/deleter.go` - file cleanup utilities
  - `internal/server/api/*.go` - error response formatting (multiple handler files)
  - `internal/utils/` - new utility files will be added
- No breaking changes to public APIs or behavior

