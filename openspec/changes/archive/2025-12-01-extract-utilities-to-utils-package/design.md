## Context

Currently, utility functions are scattered across multiple packages:
- File path generation and unique ID generation in `internal/server/service/runner/runner.go`
- File cleanup utilities in both `runner.go` and `internal/server/service/deleter/deleter.go`
- Error response formatting duplicated across multiple API handler files
- Environment variable manipulation in `runner.go`

The `internal/utils/` package currently only contains `json.go` with JSON validation utilities. This refactoring will expand it to include other pure utility functions.

## Goals / Non-Goals

### Goals
- Centralize pure utility functions in `internal/utils/` package
- Eliminate code duplication (especially `respondError` function)
- Improve code discoverability and reusability
- Maintain all existing functionality and behavior
- Keep utilities pure (no business logic, minimal dependencies)

### Non-Goals
- Refactoring business logic (only pure utilities)
- Changing utility function signatures or behavior
- Adding new utility functions beyond what exists
- Modifying test strategies (maintain existing coverage)

## Decisions

### Decision: File Organization

Utilities will be organized into separate files by domain:
- `paths.go` - file path generation and resolution
- `id.go` - unique ID generation
- `files.go` - file cleanup and filesystem utilities
- `http.go` - HTTP response formatting utilities
- `env.go` - environment variable manipulation utilities

**Rationale**: Grouping by domain makes utilities easier to find and maintains clear separation of concerns. Each file has a focused purpose.

**Alternatives considered**:
- Single `utils.go` file - rejected because it would become too large and hard to navigate
- Grouping by source package - rejected because utilities should be organized by purpose, not origin

### Decision: Package Dependencies

The utils package will have minimal dependencies:
- Standard library only (no internal package dependencies except possibly `config` if needed)
- No business logic types (e.g., no `database.FunctionMetadata` in function signatures)

**Rationale**: Pure utilities should be independent and reusable. If a utility needs business logic types, it should remain in the service package.

**Alternatives considered**:
- Allowing database types in utilities - rejected because it creates coupling and reduces reusability
- Moving utilities that depend on business types - these will remain in their original packages

### Decision: Error Handling

Utilities that return errors will use standard Go error types, not custom error types from service packages.

**Rationale**: Utilities should be generic and not tied to specific error types from business logic layers.

**Alternatives considered**:
- Using service-specific error types - rejected because it creates coupling

## Risks / Trade-offs

### Risk: Breaking Changes During Migration
- **Mitigation**: Careful extraction with comprehensive testing. All imports updated atomically.

### Risk: Over-abstraction
- **Mitigation**: Only extract pure utilities with no business logic. Keep utilities focused and simple.

### Risk: Circular Dependencies
- **Mitigation**: Utils package will not import from other internal packages (except possibly config). Services import utils, not vice versa.

## Migration Plan

1. Create new utility files in `internal/utils/` with extracted functions
2. Update function signatures to remove package-specific types where possible
3. Update all imports across codebase to use new utils package
4. Remove original utility functions from source packages
5. Run tests to ensure no functionality is lost
6. Verify no circular dependencies introduced

## Open Questions

None - the scope is clear and well-defined.

