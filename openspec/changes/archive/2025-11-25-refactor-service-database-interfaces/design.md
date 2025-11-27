## Context

The current service layer (`DeploymentService` and `FunctionRunner`) depends on the concrete `*database.DB` type. This creates a testing challenge because:

1. The `DB` struct uses `*pgxpool.Pool` (concrete type), making direct mocking difficult
2. Unit testing services requires either real database connections (integration tests) or complex SQL pattern testing workarounds
3. The project's testing documentation already recommends interface-based design as a solution

## Goals / Non-Goals

### Goals

- Enable unit testing of services with database mocks
- Maintain backward compatibility (existing code continues to work)
- Follow Go interface best practices (small, focused interfaces)
- Align with the project's testing documentation recommendations

### Non-Goals

- Refactoring the database layer itself (DB struct remains unchanged)
- Changing the database query implementation
- Modifying API handlers (they continue to pass concrete DB instances)
- Adding new database operations or changing existing ones

## Decisions

### Decision: Use Multiple Small Interfaces

**What**: Create separate interfaces for each database operation rather than one large interface.

**Why**:

- Follows Go interface best practices (accept interfaces, return structs)
- Services only depend on what they actually use
- Easier to mock specific operations in tests
- Better separation of concerns

**Interfaces**:

- `FunctionUpserter` - for `UpsertFunction()` (used by `DeploymentService`)
- `FunctionMetadataGetter` - for `GetFunctionMetadata()` (used by `FunctionRunner`)
- `FunctionBinaryGetter` - for `GetFunctionBinary()` (used by `FunctionRunner`)
- `FunctionEnvVarsGetter` - for `GetFunctionEnvVars()` (used by `FunctionRunner`)
- `FunctionRepository` - combines all interfaces (convenience for `FunctionRunner`)

**Alternatives considered**:

- Single large `Database` interface: Too broad, violates interface segregation
- Interface per service: Would duplicate method signatures unnecessarily

### Decision: Place Interfaces in database Package

**What**: Define interfaces in `internal/database/query.go` alongside the implementations.

**Why**:

- Interfaces live close to their implementations
- Clear ownership and discoverability
- Follows Go conventions (interfaces near implementations)
- Easy to see what methods are available

**Alternatives considered**:

- Separate `interfaces.go` file: Unnecessary file split for small interfaces
- Package-level interfaces: Would require separate package, adds complexity

### Decision: Maintain Backward Compatibility

**What**: `*database.DB` continues to implement all interfaces automatically (no code changes needed).

**Why**:

- Zero breaking changes to existing code
- API handlers don't need modification
- Gradual migration path
- Existing tests continue to work

**Implementation**: Go's implicit interface satisfaction means `*database.DB` automatically implements interfaces if it has matching methods (which it does).

## Risks / Trade-offs

### Risk: Interface Proliferation

**Risk**: Too many small interfaces could become hard to manage.

**Mitigation**:

- Keep interfaces focused on actual usage patterns
- Use combined `FunctionRepository` interface where appropriate
- Document interface relationships clearly

### Risk: Over-Abstraction

**Risk**: Adding interfaces might be premature if testing needs are minimal.

**Mitigation**:

- Project documentation already recommends this approach
- Testing requirements explicitly call for mockable dependencies
- Interfaces are small and focused, not over-engineered

### Trade-off: Interface Location

**Trade-off**: Interfaces in database package vs. service packages.

**Decision**: Database package is correct because:

- Interfaces describe database operations, not service operations
- Services depend on database abstractions, not the reverse
- Follows dependency inversion principle

## Migration Plan

1. **Add interfaces** to `internal/database/query.go` (no breaking changes)
2. **Update `DeploymentService`** to use `FunctionUpserter` interface
3. **Update `FunctionRunner`** to use `FunctionRepository` interface
4. **Verify compilation** - all code should compile without changes (backward compatible)
5. **Existing database tests** - no changes required (they test SQL patterns, which still work)
6. **Add service tests** - create unit tests for services using interface mocks
7. **Update documentation** - reflect new testing capabilities and relationship to existing tests

**Rollback**: If issues arise, revert service changes. Interfaces can remain (they don't break anything).

## Relationship to Existing Database Tests

The existing database tests in `internal/database/query_test.go` use "SQL pattern testing" - they test SQL queries directly through pgxmock, not the actual `DB` methods. This approach:

- **Continues to work** - No changes needed to existing tests
- **Tests SQL correctness** - Validates query patterns, parameter binding, error handling
- **Limitation** - Doesn't test the actual `DB.UpsertFunction()` etc. methods

With the new interfaces, we have two complementary testing approaches:

1. **SQL Pattern Tests** (existing) - Test SQL queries directly through mocks
2. **Interface-Based Tests** (new) - Test service layer with mock implementations

The interfaces enable service testing without requiring changes to the database query layer tests. Future improvements could add tests that exercise actual `DB` methods through interfaces, but this is optional and not required for this change.

## Relationship to Existing Database Tests

The existing database tests in `internal/database/query_test.go` use "SQL pattern testing" as documented in `docs/testing/db-unit-testing.md`. These tests:

- **Test SQL queries directly** through pgxmock, not the actual `DB` methods
- **Validate SQL correctness** - query patterns, parameter binding, error handling
- **Continue to work** - No changes needed, they're independent of the interfaces

**Example from existing tests:**

```go
// Tests SQL pattern directly, not DB.UpsertFunction()
mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1")
tx, _ := mock.Begin(ctx)
tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name)
```

**With new interfaces:**

- Services can be tested with mock implementations of the interfaces
- Database query layer tests remain unchanged (they test SQL patterns)
- Both approaches are complementary:
  - SQL pattern tests validate query correctness
  - Interface-based tests validate service business logic

**Note:** Testing actual `DB` methods (rather than just SQL patterns) would require refactoring `DB` to use a pool interface. See separate proposal `refactor-db-pool-interface` for this improvement.

## Open Questions

None - this is a straightforward refactoring with clear benefits and minimal risk.
