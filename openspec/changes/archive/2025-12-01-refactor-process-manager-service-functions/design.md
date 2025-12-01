## Context

The process manager service (`internal/server/service/processmanager/processmanager.go`) currently has a monolithic structure with a large `StartProcess()` function (107 lines) that handles multiple responsibilities. The service also has similar functions (`StopProcess`, `DisableProcess`, `EnableProcess`) that share common patterns but are duplicated across implementations.

## Goals

- Improve code readability by breaking large functions into smaller, focused functions
- Extract common patterns into reusable helper functions
- Organize code into logical files within the same package
- Maintain all existing behavior and error handling
- Keep functions under 50 lines where possible

## Non-Goals

- Changing the public API or service interface
- Modifying error types or response structures
- Changing database query patterns
- Adding new functionality

## Decisions

### Decision: Split into Multiple Files Within Same Package

**Rationale**: The process manager service has distinct operations (start, stop, enable/disable) that can be logically separated into different files while maintaining the same package. This improves discoverability and makes the codebase easier to navigate.

**Alternatives considered**:
- Keep everything in one file: Rejected because the file would become too large and harder to navigate
- Split into separate packages: Rejected because these operations are tightly coupled and share types/helpers

### Decision: Extract Helper Functions for Common Patterns

**Rationale**: Functions like `StartProcess`, `StopProcess`, `DisableProcess`, and `EnableProcess` share common patterns:
- Function metadata retrieval
- Process state validation
- Database operations

Extracting these into helper functions reduces duplication and makes the code more maintainable.

**Alternatives considered**:
- Keep duplication: Rejected because it makes maintenance harder and increases risk of inconsistencies
- Create a separate validation service: Rejected as over-engineering for this refactoring scope

### Decision: Keep Functions Under 50 Lines

**Rationale**: Functions under 50 lines are easier to understand, test, and maintain. This is a general best practice that improves code quality.

**Alternatives considered**:
- No size limit: Rejected because large functions are harder to understand
- Stricter limit (30 lines): Rejected as potentially too restrictive for some operations

## Risks / Trade-offs

- **Risk**: Breaking existing behavior during refactoring
  - **Mitigation**: Maintain all existing tests, add new tests for extracted functions, verify behavior manually

- **Risk**: Over-extraction leading to too many small functions
  - **Mitigation**: Only extract when there's clear benefit (reusability, readability, testability)

- **Risk**: File organization might not be intuitive
  - **Mitigation**: Use clear, descriptive file names and keep related functions together

## Migration Plan

1. Extract helper functions first (non-breaking)
2. Refactor existing functions to use helpers (maintains behavior)
3. Move functions to new files (no behavior change)
4. Verify all tests pass
5. Review code for any missed patterns or improvements

## Open Questions

- Should `GetProcessOverview()` stay in `processmanager.go` or move to a separate file?
  - **Decision**: Keep in `processmanager.go` as it's a general overview function, not specific to start/stop/enable/disable operations

