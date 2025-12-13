## Context

The API package currently contains all HTTP handlers in a flat structure at `internal/server/api/`. This makes it difficult to:
- Distinguish between public, user-authenticated, and admin-only endpoints
- Understand the access control structure at a glance
- Maintain and extend the API with clear separation of concerns

## Goals / Non-Goals

### Goals
- Organize API handlers by access level (public, user, admin)
- Separate shared utilities (common) from endpoint handlers
- Maintain backward compatibility at the functional level (same endpoints, same behavior)
- Improve code organization and maintainability

### Non-Goals
- Changing endpoint URLs or behavior
- Modifying authentication or authorization logic
- Adding new features or capabilities
- Changing the HTTP API specification

## Decisions

### Decision: Directory Structure by Access Level

**What**: Organize handlers into subdirectories based on access requirements:
- `common/` - Shared utilities (response, error handling)
- `public/` - Public endpoints (no authentication)
- `user/` - User-authenticated endpoints (JWT required)
- `admin/` - Admin-only endpoints (API key required)

**Why**: This structure clearly communicates access requirements and makes it easier to:
- Apply middleware at the router level
- Understand API structure
- Maintain and extend the codebase

**Alternatives considered**:
1. Organize by feature/domain (auth, functions, processes) - Rejected because access level is more important for security and middleware application
2. Keep flat structure - Rejected because it doesn't scale and lacks clarity

### Decision: Package Names Match Directory Structure

**What**: Each subdirectory will have its own package name matching the directory:
- `package common` in `common/`
- `package public` in `public/`
- `package user` in `user/`
- `package admin` in `admin/`

**Why**: This follows Go conventions and makes imports explicit about which handlers are being used.

**Alternatives considered**:
1. Keep all in `package api` - Rejected because it would require import aliases and reduce clarity
2. Use nested packages - Rejected because Go doesn't support nested packages in the traditional sense

### Decision: Shared Utilities in Common Package

**What**: Move `response.go` and `errors.go` to `common/` package since they're used across all handler types.

**Why**: These utilities are shared across public, user, and admin endpoints, so they belong in a common location.

**Alternatives considered**:
1. Duplicate utilities in each package - Rejected because it violates DRY principle
2. Keep in root api package - Rejected because we're removing the root package structure

## Risks / Trade-offs

### Risk: Import Path Changes Break Existing Code
**Mitigation**: Comprehensive search for all imports and systematic update of all references. Run full test suite to catch any missed references.

### Risk: Circular Dependencies
**Mitigation**: Common package should not import from other api subpackages. All dependencies flow one way: handlers → common, not common → handlers.

### Risk: Test File Organization
**Mitigation**: Move test files alongside source files, maintaining Go's convention of `*_test.go` files in the same package.

## Migration Plan

1. Create new directory structure
2. Move files and update package declarations
3. Update imports in moved files (especially references to common utilities)
4. Update router.go and all external imports
5. Run full test suite to verify no regressions
6. Remove old files after verification

## Open Questions

None - this is a straightforward structural refactoring with clear scope.

