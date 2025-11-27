## Context

The current `DB` struct uses a concrete `*pgxpool.Pool` type, which prevents injecting mocks for testing. This limitation is documented in `docs/testing/db-unit-testing.md`, which describes the "SQL pattern testing" workaround. While SQL pattern tests validate query correctness, they don't test:

- Actual method implementations (`DB.UpsertFunction()`, etc.)
- Error handling within methods
- Transaction rollback logic in methods
- Integration between method logic and SQL execution

With the service layer now using interfaces (from `refactor-service-database-interfaces`), we can complete the testing story by enabling method-level testing of the database layer itself.

## Goals / Non-Goals

### Goals

- Enable unit testing of actual `DB` methods with mocks
- Test error handling and transaction logic within methods
- Maintain backward compatibility (existing code continues to work)
- Complement existing SQL pattern tests (both approaches remain valid)

### Non-Goals

- Removing existing SQL pattern tests (they remain useful)
- Changing database query logic or SQL
- Modifying service layer (already uses interfaces)
- Changing API or behavior

## Decisions

### Decision: Create DBPool Interface

**What**: Create a `DBPool` interface that abstracts the pool operations needed by `DB` methods.

**Why**:

- Enables mock injection for testing
- Minimal interface surface (only methods actually used)
- `*pgxpool.Pool` already implements these methods, so automatic compatibility
- Follows dependency inversion principle

**Interface Methods**:

```go
type DBPool interface {
    Begin(ctx context.Context) (pgx.Tx, error)
    QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
    Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
    Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)
    Ping(ctx context.Context) error
    Close()
}
```

**Alternatives considered**:

- Use `pgxpool.PgxPoolIface` directly: This is pgxmock's interface, but we want our own abstraction
- Larger interface with all pool methods: Too broad, violates interface segregation

### Decision: Keep Existing SQL Pattern Tests

**What**: Maintain existing SQL pattern tests alongside new method-level tests.

**Why**:

- SQL pattern tests validate query correctness independently
- Method-level tests validate implementation logic
- Both approaches are complementary and provide different value
- No reason to remove working tests

**Test Strategy**:

- SQL pattern tests: Continue to test SQL queries directly
- Method-level tests: Test actual `DB` methods with mocks
- Both test suites run and provide coverage

### Decision: Backward Compatible Refactoring

**What**: `*pgxpool.Pool` automatically implements `DBPool` interface, so no breaking changes.

**Why**:

- Zero impact on existing code
- No changes needed to callers
- Gradual migration path
- Existing tests continue to work

**Implementation**: Go's implicit interface satisfaction means `*pgxpool.Pool` automatically implements `DBPool` if it has matching methods (which it does).

## Risks / Trade-offs

### Risk: Interface Too Narrow

**Risk**: Interface might miss methods needed in future.

**Mitigation**:

- Interface includes all methods currently used by `DB`
- Easy to extend interface if needed (backward compatible)
- Can add methods without breaking existing code

### Risk: Test Duplication

**Risk**: Method-level tests might duplicate SQL pattern tests.

**Mitigation**:

- Tests serve different purposes (SQL correctness vs. method logic)
- Method-level tests focus on error handling, transactions, business logic
- SQL pattern tests focus on query structure and parameter binding
- Both provide value and complement each other

### Trade-off: Test Coverage vs. Complexity

**Trade-off**: More tests mean more maintenance, but better coverage.

**Decision**: The value of testing actual method implementations outweighs the maintenance cost. Method-level tests catch bugs that SQL pattern tests miss (error handling, transaction logic).

## Migration Plan

1. **Add `DBPool` interface** to `internal/database/database.go`
2. **Update `DB` struct** to use `DBPool` interface instead of `*pgxpool.Pool`
3. **Verify compilation** - all code should compile (backward compatible)
4. **Add method-level tests** - create tests for actual `DB` methods using mocks
5. **Run all tests** - verify both SQL pattern tests and method-level tests pass
6. **Update documentation** - reflect new testing capabilities

**Rollback**: If issues arise, revert `DB` struct change. Interface can remain (doesn't break anything).

## Relationship to Existing Tests

### Current State (SQL Pattern Tests)

Existing tests in `internal/database/query_test.go` test SQL patterns directly:

- Test SQL queries through pgxmock
- Validate query structure and parameter binding
- Don't test actual `DB` methods

### New State (Method-Level Tests)

New tests will test actual `DB` methods:

- Create `DB` instance with mock pool
- Call `db.UpsertFunction()`, `db.GetFunctionMetadata()`, etc.
- Test error handling, transaction logic, method behavior
- Validate that methods work correctly end-to-end

### Complementary Approaches

Both test approaches provide value:

- **SQL Pattern Tests**: Validate SQL correctness, parameter binding, query structure
- **Method-Level Tests**: Validate method logic, error handling, transaction behavior, integration

## Open Questions

None - this is a straightforward refactoring with clear benefits.
