# Design: Query Layer Refactoring

## Context

The current `internal/database/query.go` file contains approximately 250 lines with 5 query methods, their interfaces, and result types. As the application grows, this file will become increasingly difficult to navigate. The refactoring aims to improve code organization without changing any behavior or breaking existing functionality.

## Goals / Non-Goals

**Goals:**
- Improve code organization and discoverability
- Make it easier to locate specific query implementations
- Maintain clear separation of concerns (one query per file)
- Keep all existing functionality and behavior unchanged
- Preserve backward compatibility for all consumers

**Non-Goals:**
- Change query behavior or logic
- Modify database schema or query performance
- Add new queries or features
- Change the `database.DB` struct or its role as query receiver

## Decisions

### Decision 1: Split Files Within `database` Package

**Rationale:** Go does not allow defining methods on types from other packages. Since query methods are receivers on `*database.DB`, they must remain in the `database` package. Splitting into separate files provides better organization while maintaining the necessary package structure.

**Alternatives Considered:**
- Keep everything in `query.go` - Rejected: doesn't scale well as queries grow
- Create `internal/database/query/` sub-package - Rejected: Go doesn't allow defining methods on types from other packages (`*database.DB` cannot have methods defined in a different package)
- Create `internal/queries/` at same level as `database/` - Rejected: queries are tightly coupled to database operations and must remain in database package to define methods on `*DB`
- Split files but keep in `database/` package - **Selected**: Provides organization benefits while respecting Go's package constraints

### Decision 2: File Organization Strategy

Each query gets its own file containing:
- The query method implementation (as receiver on `*DB` within the database package)
- The specific interface for that query (e.g., `FunctionUpserter`)
- Any query-specific error types or constants

Shared types go into dedicated files:
- `types.go` - Result types like `FunctionResult`, `FunctionMetadata`
- `interfaces.go` - Composite interfaces like `FunctionRepository`

**Rationale:** This provides maximum clarity - when you need to find or modify a specific query, you know exactly which file to open. Shared types are centralized to avoid duplication. All files remain in the `database` package to allow methods on `*DB`.

### Decision 3: Keep `DB` as Query Receiver

All query methods remain as methods on `*DB` within the `database` package.

**Rationale:** 
- Maintains backward compatibility
- `DB` struct owns the connection pool, so it's the natural receiver for database operations
- Avoids creating unnecessary wrapper types
- Keeps the architecture simple and familiar
- Required by Go: methods must be defined in the same package as the receiver type

**Implementation:** Query files are in the `database` package and define methods on `*DB` directly.

### Decision 4: No Import Path Updates Needed

All files continue to import from the `database` package:
```go
import "trezo-funk/internal/database"
```

**Rationale:** Since all query files remain in the `database` package, no import changes are required. All types (interfaces, result types, and `DB`) are available from the same package import. This simplifies the refactoring and maintains backward compatibility.

### Decision 5: Test File Organization

Keep `query_test.go` in the `database` package.

**Rationale:**
- Tests stay with the code they test (same package)
- Integration tests can still use real database connections
- No package changes needed since query code remains in database package

## File Mapping

| Current File | New Files |
|-------------|-----------|
| `query.go` (250 lines) | `query-upsert.go` (~75 lines)<br>`query-metadata.go` (~25 lines)<br>`query-binary.go` (~25 lines)<br>`query-envvars.go` (~35 lines)<br>`query-delete.go` (~30 lines)<br>`types.go` (~20 lines)<br>`interfaces.go` (~40 lines) |
| `query_test.go` | `query_test.go` (same package, no import changes needed) |

## Risks / Trade-offs

### Risk: Import Churn
**Mitigation:** All import updates are mechanical and can be done systematically. The compiler will catch any missed imports.

### Risk: Breaking Existing Code
**Mitigation:** 
- No behavior changes, only code movement
- Comprehensive test suite will catch any issues
- All query methods maintain same signatures

### Trade-off: More Files vs Single File
**Benefit:** Easier navigation, clearer organization, better for team collaboration
**Cost:** More files to manage (7 files instead of 1)
**Decision:** Benefits outweigh costs as codebase grows

## Migration Plan

1. Create separate query files in `database` package
2. Update tests to verify functionality preserved
3. Remove old `query.go` file
4. Run full test suite
5. Verify application builds and runs

**Rollback:** If issues arise, revert commit - no database changes involved, purely code organization.

**Note:** During implementation, we discovered that Go does not allow defining methods on types from other packages. Therefore, all query files remain in the `database` package rather than a separate sub-package. This achieves the same organizational benefits (separate files for each query) while respecting Go's package constraints.

## Open Questions

None - this is a straightforward refactoring with clear scope and implementation path.

