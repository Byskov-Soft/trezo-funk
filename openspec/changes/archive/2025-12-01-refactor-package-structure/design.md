# Design: Package Structure Refactoring

## Context

The trezo-funk codebase has grown to include multiple API endpoints, service layers, and database operations. The current flat structure in `internal/server/api/` contains 19 files, including 4 process management endpoints that are closely related. Service packages have varying levels of organization, and we need to ensure consistency and discoverability.

## Goals

- Improve code discoverability by grouping related functionality
- Make it easier to locate related API handlers and services
- Ensure consistent package organization patterns across the codebase
- Follow Go community best practices for package structure
- Maintain clear separation of concerns

## Non-Goals

- Changing API behavior or breaking existing functionality
- Refactoring business logic (only organizational changes)
- Changing import paths for external consumers (internal refactoring only)

## Decisions

### Decision: Group Process Management Handlers

**What**: Create `internal/server/api/process/` subdirectory for process management endpoints.

**Why**: The four process management endpoints (`process_start.go`, `process_stop.go`, `process_enable.go`, `process_disable.go`) are closely related and represent a cohesive domain. Grouping them improves discoverability.

**Alternatives considered**:

- Keep flat structure: Rejected - too many files in single directory reduces discoverability
- Group all handlers by domain: Considered but deferred - other handlers are more diverse and don't form clear groups yet

### Decision: Keep Core Handlers in Root API Directory

**What**: Keep core handlers (`deploy.go`, `funk.go`, `health.go`, `test.go`, `resource_delete.go`, `status.go`) in `internal/server/api/` root.

**Why**: These handlers serve different purposes and don't form a cohesive group. The process management handlers are the clearest candidate for grouping.

**Alternatives considered**:

- Group by HTTP method: Rejected - not semantically meaningful
- Group by feature domain: Considered but core handlers are diverse enough that grouping doesn't add value

### Decision: Verify Service Package Consistency

**What**: Review all service packages to ensure consistent structure, naming, and organization patterns.

**Why**: Services should follow consistent patterns for maintainability. Current services have varying file organization (some single-file, some multi-file).

**Pattern to verify**:

- Each service in its own subdirectory
- Consistent naming conventions (service name matches directory name)
- Consistent file organization (main service file, helper files when needed)

### Decision: Maintain Database Query File Organization

**What**: Verify current `query-*.go` file organization is optimal, but likely keep as-is.

**Why**: Database query files are already well-organized with one query per file and clear naming. This pattern works well and follows Go best practices.

**Verification needed**: Ensure all queries follow the pattern and no queries are misplaced.

### Decision: Document Organization Principles

**What**: Create or update documentation describing package organization principles and conventions.

**Why**: Future development should follow consistent patterns. Documenting principles helps maintain consistency as the codebase grows.

## Risks / Trade-offs

- **Risk**: Import path changes could break internal references

  - **Mitigation**: Use IDE refactoring tools and verify all imports are updated. Run full test suite.

- **Risk**: Moving files could make git history harder to follow

  - **Mitigation**: Use `git mv` to preserve history. Document changes clearly in commit messages.

- **Risk**: Over-organization could make simple changes more complex

  - **Mitigation**: Only group when there's clear benefit. Keep core handlers flat if grouping doesn't add value.

- **Trade-off**: Subdirectories add slight import path complexity
  - **Benefit**: Better organization and discoverability outweighs minor import path changes

## Migration Plan

1. Review current structure and identify grouping opportunities
2. Create subdirectories for grouped handlers
3. Move files using `git mv` to preserve history
4. Update all import statements
5. Verify tests pass
6. Update documentation

## Open Questions

- Should utility files (`response.go`, `errors.go`, `status.go`) remain in root or be grouped?

  - **Decision**: Keep in root - these are shared utilities used across handlers, not domain-specific handlers

- Should we group other handlers in the future?
  - **Decision**: Evaluate on a case-by-case basis. Only group when handlers form a cohesive domain.

## Important

- If you need to run database tests, do this at the very end by running "task test", which will spin up a test database and run all tests including the database tests.
- Ignore e2e tests
