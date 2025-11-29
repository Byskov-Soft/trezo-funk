# Design: Function Deletion Endpoint

## Context

The system currently supports deploying functions via `POST /api/deploy` and executing them via `POST /api/funk/<function-name>`. However, there is no mechanism to remove functions once deployed. This leads to accumulation of unused functions in both the database and filesystem cache (`/tmp/trezo-funk/`).

## Goals / Non-Goals

### Goals
- Provide REST endpoint for deleting functions by name
- Remove function and environment variables from database atomically
- Clean up all cached files (binaries and JSON payloads) from filesystem
- Ensure idempotent behavior (deleting non-existent function returns success)
- Follow existing architecture patterns (handler → service → database)
- Prevent accidental deletion of similarly-named functions (e.g., deleting `test-funk` should not affect `test-funk-two`)

### Non-Goals
- Authorization/authentication mechanisms (deferred for future security work)
- Soft delete or function versioning (hard delete only)
- Batch deletion of multiple functions
- Audit logging of deletions (can be added later)

## Decisions

### Decision: Use DELETE /api/funk/<function-name>

**Rationale**: 
- RESTful convention: DELETE method on resource endpoint
- Consistent with execution endpoint (`POST /api/funk/<function-name>`)
- Clear semantic meaning

**Alternatives considered**:
- `DELETE /api/deploy/<function-name>` - Less intuitive, deploy is typically for creation/updates
- `POST /api/funk/<function-name>/delete` - Not RESTful, unnecessarily verbose

### Decision: Idempotent deletion (always return 200 OK)

**Rationale**:
- Simplifies client logic (no need to handle 404 differently)
- Aligns with idempotency principle (multiple identical requests have same effect)
- Deletion goal is achieved whether function existed or not

**Alternatives considered**:
- Return 404 if function doesn't exist - More informative but breaks idempotency
- Return 204 No Content - Standard for successful DELETE, but 200 is also valid

### Decision: Delete function by name (not ID)

**Rationale**:
- Consistent with execution endpoint which uses name
- Clients typically know function names, not internal IDs
- Matches existing API patterns

### Decision: Filesystem cleanup uses exact ID matching

**Rationale**:
- Files are named `/tmp/trezo-funk/<id>-<timestamp>` and `/tmp/trezo-funk/<id>-<timestamp>.json`
- Using function ID ensures we only delete files for the specific function
- Pattern `/tmp/trezo-funk/<id>-*` will match all versions of that function's files
- No risk of deleting files for functions with similar names (they have different IDs)

**Implementation**:
1. Query database to get function ID by name
2. Delete function from database (CASCADE deletes environment variables)
3. Use glob pattern `/tmp/trezo-funk/<id>-*` to find all files
4. Delete all matched files (both binaries and JSON files)

### Decision: Database CASCADE delete for environment variables

**Rationale**:
- Foreign key constraint with CASCADE already exists in schema
- Ensures atomic deletion of function and all related data
- Simplifies deletion logic (no explicit environment variable deletion needed)

**Note**: Current schema needs verification - if CASCADE is not configured, we'll need to explicitly delete environment variables first (similar to update operation).

### Decision: Service layer handles both database and filesystem operations

**Rationale**:
- Consistent with existing deployer and runner services
- Keeps handler focused on HTTP concerns
- Enables testing of business logic independently

**Structure**:
```
Handler (api/delete.go)
  ↓
Service (service/deleter/deleter.go)
  ↓
Database (database/query.go)
```

## Risks / Trade-offs

### Risk: Filesystem cleanup failure doesn't fail the deletion

**Mitigation**: 
- Database deletion succeeds first (source of truth)
- Filesystem cleanup is best-effort
- Log errors but don't fail the HTTP request
- Files in `/tmp` are ephemeral anyway (cleared on restart)

### Risk: Race condition if function is being executed during deletion

**Impact**: 
- Execution might fail if function is deleted mid-execution
- Cached binary might be deleted while in use

**Mitigation**: 
- Accept this risk for now (no locking mechanism)
- Caller is responsible for ensuring function is not in use
- Future enhancement: implement soft delete or reference counting

### Risk: Deleting wrong function due to typo

**Mitigation**:
- Idempotent behavior means re-running won't cause harm
- Future enhancement: add confirmation parameter or dry-run mode
- Security/authorization layer (future) can add additional safeguards

## Migration Plan

No migration needed - this is a new endpoint with no impact on existing functionality.

## Testing Strategy

### Decision: Follow funk_test.go pattern for handler tests

**Rationale**:
- Consistent testing approach across API handlers
- Real filesystem operations verify actual cleanup behavior
- Mocked database and HTTP layers provide isolation
- t.TempDir() provides automatic cleanup

**Test Structure**:
```
Handler Tests (delete_test.go):
  - HTTP: Real (httptest)
  - Database: Mocked (pgxmock)
  - Filesystem: Real (t.TempDir())

Service Tests (deleter_test.go):
  - Database: Mocked (interface)
  - Filesystem: Real (temporary files)

Database Tests (query_test.go):
  - Unit: Mocked (pgxmock)
  - Integration: Real PostgreSQL
```

### Key Test Scenarios

**Handler Tests**:
1. Successful deletion - create real files, verify deletion, check 200 OK
2. Idempotent deletion - no files created, verify 200 OK
3. Multiple files cleanup - create multiple versions, verify all deleted
4. Filesystem error - simulate permission error, verify 200 OK still returned
5. Database error - mock DB failure, verify 500 error
6. Empty function name - verify 400 Bad Request
7. Content-Type verification - ensure JSON responses

**Service Tests**:
1. Service calls database correctly
2. Filesystem cleanup uses correct glob pattern
3. Only files for specified function ID are deleted
4. Cleanup handles missing files gracefully

**Database Tests**:
1. Unit: Mock SQL execution and verify statements
2. Integration: Test CASCADE delete with real database
3. Integration: Test idempotent behavior
4. Integration: Test transactional rollback on error

## Open Questions

None - all requirements clarified with user.

