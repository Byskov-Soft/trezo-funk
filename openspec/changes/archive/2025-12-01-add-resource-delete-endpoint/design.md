# Design: Resource Delete Endpoint

## Context

The system currently supports:
- Deleting functions via `DELETE /api/funk/{function-name}` (does not stop running processes)
- Stopping processes via `POST /api/process/{function-name}/stop`
- Starting processes via `POST /api/process/{function-name}/start`

However, there is no unified endpoint that handles both stopping a running process and deleting the function in a single operation. This can lead to orphaned processes if a user deletes a function while its process is running.

## Goals / Non-Goals

### Goals
- Provide unified DELETE endpoint for both functions and processes
- Automatically stop running processes before deletion
- Clean up all resources (database records, binaries, payloads) after stopping process
- Ensure idempotent behavior (deleting non-existent resource returns success)
- Follow existing architecture patterns (handler → service → database/process management)

### Non-Goals
- Replacing existing `/api/funk/{function-name}` DELETE endpoint (both endpoints coexist)
- Batch deletion of multiple resources
- Soft delete or resource versioning (hard delete only)
- Audit logging of deletions (can be added later)

## Decisions

### Decision: Use DELETE /api/resource/<name>/delete

**Rationale**: 
- RESTful convention: DELETE method on resource endpoint
- Clear semantic meaning: "delete this resource"
- Consistent with existing endpoint patterns (`/api/funk/{name}`, `/api/process/{name}/stop`)
- Path pattern `/api/resource/<name>/delete` makes it clear this is a unified resource deletion endpoint

**Alternatives considered**:
- `DELETE /api/resource/<name>` - More RESTful but less explicit about deletion
- `POST /api/resource/<name>/delete` - Not RESTful, unnecessarily verbose
- Extending existing `/api/funk/{name}` DELETE - Would break existing behavior, less clear for processes

### Decision: Stop process before deletion

**Rationale**:
- Prevents orphaned processes after function deletion
- Ensures clean resource cleanup
- Matches user expectation: "delete this resource" should stop everything related to it

**Alternatives considered**:
- Delete without stopping - Leaves orphaned processes (current behavior of `/api/funk/{name}`)
- Stop but don't delete - Doesn't fulfill deletion requirement

### Decision: Idempotent deletion (always return 200 OK)

**Rationale**:
- Simplifies client logic (no need to handle 404 differently)
- Aligns with idempotency principle (multiple identical requests have same effect)
- Deletion goal is achieved whether resource existed or not
- Consistent with existing `/api/funk/{name}` DELETE endpoint behavior

**Alternatives considered**:
- Return 404 if resource doesn't exist - More informative but breaks idempotency
- Return 204 No Content - Standard for successful DELETE, but 200 is also valid

### Decision: Extend DeletionService with process management integration

**Rationale**:
- Reuses existing deletion logic for database and filesystem cleanup
- Integrates with ProcessManagementService for stopping processes
- Maintains separation of concerns (deletion service orchestrates, process manager handles process lifecycle)
- Follows existing service pattern (deployment service integrates with process management)

**Alternatives considered**:
- Create new ResourceDeletionService - Duplicates deletion logic unnecessarily
- Add process stopping to existing Delete handler - Violates separation of concerns

## Implementation Approach

1. **Handler Layer** (`internal/server/api/resource_delete.go`):
   - Extract resource name from URL path
   - Create context with timeout
   - Call extended deletion service
   - Format HTTP response

2. **Service Layer** (`internal/server/service/deleter/deleter.go`):
   - Check if resource is a process (has PID or enabled flag)
   - If process is running, call ProcessManagementService.StopProcess()
   - Then proceed with existing deletion logic (database + filesystem cleanup)
   - Handle errors appropriately

3. **Router** (`internal/server/router.go`):
   - Register `DELETE /api/resource/{name}/delete` route
   - Apply authentication middleware
   - Use closure to access deletion service and process management service

## Risks / Trade-offs

- **Risk**: Process stop might fail, blocking deletion
  - **Mitigation**: Log error but continue with deletion (best-effort cleanup)
  
- **Risk**: Race condition if process starts between stop and delete
  - **Mitigation**: Process stop clears PID from database, so new process won't be associated with deleted function

- **Trade-off**: Two deletion endpoints (`/api/funk/{name}` and `/api/resource/{name}/delete`)
  - **Rationale**: Maintains backward compatibility, allows gradual migration

## Migration Plan

1. Implement new endpoint alongside existing one
2. Document both endpoints
3. Recommend new endpoint for process deletion
4. Consider deprecating old endpoint in future (not in this change)

## Open Questions

- None - design is straightforward extension of existing patterns

