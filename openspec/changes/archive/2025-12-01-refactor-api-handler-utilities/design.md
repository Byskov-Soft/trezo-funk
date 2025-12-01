## Context

API handlers in `internal/server/api/` have duplicated patterns for:

- JSON response formatting (setting Content-Type, WriteHeader, Encode)
- Error handling (mapping service errors to HTTP status codes)
- Request validation (checking URL parameters)

This duplication makes it harder to maintain consistency and update error handling globally.

## Goals / Non-Goals

**Goals:**

- Extract common response formatting into shared utilities
- Centralize error handling logic for service-to-HTTP mapping
- Reduce code duplication across handlers
- Maintain 100% backward compatibility (identical API responses)

**Non-Goals:**

- Changing API response formats
- Adding new validation frameworks
- Refactoring request parsing logic (already handled by services)
- Moving utilities outside the `api` package (they're API-specific)

## Decisions

**Decision: Create `response.go` and `errors.go` in `api` package**

- **Rationale**: These utilities are API-specific (HTTP response formatting, error-to-status mapping). They belong in the `api` package alongside handlers, not in `utils` which contains general-purpose utilities.

- **Alternatives considered**:
  - Put in `internal/utils/`: Rejected because these are HTTP-specific, not general utilities
  - Create separate `api/response` and `api/errors` packages: Rejected as over-engineering for simple utilities

**Decision: Keep error handlers as separate functions per service type**

- **Rationale**: Different services have different error types (DeploymentError, DeletionError, ProcessManagementError) with different status code mappings. Separate functions provide clear, type-safe interfaces.

- **Alternatives considered**:
  - Single generic `HandleServiceError`: Rejected because it would require type assertions and lose type safety
  - Interface-based approach: Rejected as unnecessary complexity for current needs

**Decision: Use existing `utils.RespondError` for error responses**

- **Rationale**: `utils.RespondError` already exists and provides consistent error format. Error handlers should use it rather than duplicating error response logic.

- **Alternatives considered**:
  - Create new error response utility: Rejected to avoid duplication with existing utility

## Risks / Trade-offs

- **Risk**: Refactoring might introduce subtle behavior changes

  - **Mitigation**: Comprehensive test coverage, verify all existing tests pass, manual API testing

- **Risk**: Over-abstraction making code harder to understand

  - **Mitigation**: Keep utilities simple and focused, maintain clear function names

- **Trade-off**: Additional indirection layer
  - **Benefit**: Centralized logic makes future changes easier, reduces duplication

## Migration Plan

1. Create new utility files (`response.go`, `errors.go`) with tests
2. Refactor handlers one at a time, updating tests as we go
3. Remove old duplicate functions after all handlers are migrated
4. Run full test suite to verify behavior unchanged
5. No breaking changes - all API responses remain identical

## Open Questions

None - this is a straightforward refactoring with clear scope.
