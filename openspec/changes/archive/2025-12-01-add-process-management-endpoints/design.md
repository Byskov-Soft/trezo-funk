# Design: Process Management Endpoints

## Context

The system currently supports long-running processes that are automatically started during deployment and monitored by a scheduler. However, there's no way to manage these processes after deployment. Users need manual control over process lifecycle and visibility into what's running.

## Goals / Non-Goals

### Goals

- Provide API endpoints for manual process control (start, stop, enable, disable)
- Add status endpoint showing all deployed functions and their process state
- Allow manual start to bypass restart limit (MAX_PROCESS_TRY) for one-time attempts
- Allow disabling processes so scheduler ignores them (useful for maintenance)
- Maintain backward compatibility (existing processes default to enabled)

### Non-Goals

- Process resource monitoring (CPU, memory) - deferred for future work
- Process grouping or orchestration
- Graceful shutdown coordination beyond SIGTERM/SIGKILL
- Process dependency management

## Decisions

### Decision: Add `enabled` column to function table

**Rationale**:

- Simple boolean flag that clearly indicates whether scheduler should monitor the process
- NULL defaults to true for backward compatibility (existing processes are enabled)
- Only applicable to processes (functions with non-null PID or PROCESS=true)
- Allows temporary disabling without stopping the process (if running)
- Disabled processes that are running continue running (preserves evidence if there's an issue)

**Alternatives considered**:

- Separate `process` table - More complex, requires joins, overkill for single flag
- Status enum column - More complex, harder to query, unnecessary for current needs
- External configuration - Not persistent, lost on restart

### Decision: Manual start bypasses MAX_PROCESS_TRY but only attempts once

**Rationale**:

- Manual start is an explicit user action, so restart limit shouldn't apply
- However, we only attempt once to avoid infinite loops if process immediately crashes
- User can call start again if needed
- Clear separation between automatic restarts (limited) and manual starts (single attempt)

**Implementation**:

- `StartProcess` in ProcessRunner already handles single start
- Need to ensure restart_count is not checked for manual starts
- Manual start should reset restart_count to 0 (fresh start)

**Alternatives considered**:

- Respect MAX_PROCESS_TRY for manual starts - Defeats purpose of manual start
- Allow multiple attempts - Could cause infinite loops if process is broken

### Decision: Status endpoint returns all functions with process status

**Rationale**:

- Single endpoint provides complete visibility
- Includes both regular functions and processes
- Shows process state (running, stopped, disabled) clearly
- Reduces need for multiple API calls

**Response format**:

```json
{
  "functions": [
    {
      "name": "my-function",
      "is_process": false,
      "process_status": null
    },
    {
      "name": "my-process",
      "is_process": true,
      "process_status": {
        "enabled": true,
        "restart_count": 0,
        "running": true
      }
    }
  ]
}
```

**Alternatives considered**:

- Separate endpoints for functions vs processes - More API calls, less convenient
- Only show processes - Less useful, doesn't show full deployment state

### Decision: Scheduler filters by enabled flag

**Rationale**:

- Disabled processes should not be automatically restarted
- NULL enabled means enabled (backward compatibility)
- Only processes with enabled=true or enabled=NULL are monitored

**Implementation**:

- Modify `GetAllProcessFunctions` query to filter by `enabled IS NULL OR enabled = true`
- Or add separate query method for enabled processes only

**Alternatives considered**:

- Check enabled flag in scheduler loop - Less efficient, query overhead
- Separate table for enabled processes - Overcomplicated

## Risks / Trade-offs

### Risk: Enabled flag confusion for non-process functions

**Mitigation**:

- Enabled flag only has meaning for processes (functions with PROCESS=true or non-null PID)
- Documentation clarifies this
- API endpoints return appropriate errors for non-process functions

### Risk: Manual start doesn't reset restart_count

**Mitigation**:

- Explicitly reset restart_count to 0 when manually starting
- Document behavior clearly

### Risk: Status endpoint performance with many functions

**Mitigation**:

- Query is simple (single SELECT with JOIN)
- Can add pagination later if needed
- Index on function.name already exists

## Migration Plan

1. Add `enabled` column as nullable BOOLEAN (defaults to NULL, which means enabled)
2. Existing processes continue to work (NULL = enabled)
3. New processes default to enabled=true
4. No data migration needed

## Additional Decisions

### Decision: Disabled processes that are running are not stopped automatically

**Rationale**:

- If a process is disabled while running, there may be an issue to investigate
- Auto-stopping would remove evidence of the problem
- User can manually stop if needed
- Process will continue running but scheduler won't restart it if it crashes

### Decision: Status endpoint keeps response minimal

**Rationale**:

- No PID needed (clients have no use for it)
- No metadata needed (description, created_at) - keep response focused
- Can extend later if needed
