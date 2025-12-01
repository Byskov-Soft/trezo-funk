# Design: Long-Running Process Support

## Context

The current system executes functions synchronously: a request comes in, the function runs, and the response is returned. This works well for request-response patterns but doesn't support long-running processes like background workers, daemons, or persistent services that need to run continuously and be automatically restarted if they crash.

## Goals / Non-Goals

### Goals

- Support deployment of long-running processes via `PROCESS=true` environment variable
- Automatically start processes immediately after deployment
- Store process PID in database for tracking and management
- Stop existing process when re-deploying the same function
- Monitor process health and automatically restart failed processes
- Prevent infinite restart loops with configurable restart limit
- Perform full binary validation (filesystem checks) before starting processes
- Keep process management separate from function execution (different concerns)

### Non-Goals

- Process grouping or orchestration (single process per function)
- Process resource limits (CPU, memory) - deferred for future work
- Process logging aggregation - processes use standard stdout/stderr
- Process health endpoints - processes are monitored via PID existence
- Graceful shutdown coordination - processes are killed via SIGTERM/SIGKILL
- Process dependencies or startup ordering

## Decisions

### Decision: Use `PROCESS=true` environment variable to identify long-running processes

**Rationale**:

- Simple, explicit flag that users can set during deployment
- Consistent with existing environment variable pattern
- Easy to detect and validate
- No breaking changes to existing deployments

**Alternatives considered**:

- Separate endpoint (e.g., `/api/deploy-process`) - More complex, requires API changes
- Function metadata field - Requires schema change and migration
- File extension or naming convention - Less explicit, harder to validate

### Decision: Store PID and restart_count in function table

**Rationale**:

- PID is needed to stop existing process on re-deployment
- PID is needed to check if process is still running
- restart_count prevents infinite restart loops
- Optional columns (nullable) so existing functions are unaffected
- Single source of truth in database

**Schema**:

```sql
ALTER TABLE function ADD COLUMN pid INTEGER;
ALTER TABLE function ADD COLUMN restart_count INTEGER DEFAULT 0;
```

**Alternatives considered**:

- Separate `process` table - More normalized but adds complexity
- Store PID in filesystem - Less reliable, harder to query
- External process manager (systemd, supervisor) - Adds external dependency

### Decision: Separate process runner service from function runner

**Rationale**:

- Different execution model: spawn and detach vs wait for response
- Different error handling: log and continue vs return error
- Different lifecycle: persistent vs ephemeral
- Separation of concerns: deployment/execution vs process management
- Enables independent testing and evolution

**Structure**:

```
DeploymentService
  ↓ (if PROCESS=true)
ProcessRunner (new service)
  ↓
Database (update PID)
```

**Alternatives considered**:

- Extend FunctionRunner - Would mix concerns, harder to test
- Single unified runner - Too complex, violates single responsibility

### Decision: Full binary validation before starting processes

**Rationale**:

- Long-running processes start immediately after deployment
- Need to catch filesystem-level issues (architecture, dependencies, interpreter) before process starts
- In-memory validation (during deployment) is insufficient
- Use existing `binary.CheckBinary()` for comprehensive validation

**Implementation**:

1. Write binary to temporary location
2. Run `binary.CheckBinary()` for full filesystem validation
3. If validation passes, start process
4. If validation fails, return error to deployment request

**Alternatives considered**:

- Skip validation - Risk of starting broken processes
- Only in-memory validation - Misses filesystem issues

### Decision: Scheduler checks process health via PID existence

**Rationale**:

- Simple and reliable: if PID doesn't exist, process is dead
- No need for health endpoints or complex monitoring
- Works for all process types (Go binaries, scripts, etc.)
- Use `os.FindProcess(pid)` and check if process exists

**Implementation**:

- Scheduler runs periodically (e.g., every 30 seconds)
- Query database for all functions with non-null PID
- For each PID, check if process exists
- Read MAX_PROCESS_TRY from server configuration (default to 10 if not set)
- If process is dead and restart_count < MAX_PROCESS_TRY, restart it
- If restart_count >= MAX_PROCESS_TRY, log error and stop attempting

**Alternatives considered**:

- Health check endpoints - Requires process modification, more complex
- Process group monitoring - More complex, requires cgroups
- External process manager - Adds dependency, less control

### Decision: Scheduler lifecycle management

**Rationale**:

- Scheduler is started once during server initialization
- Runs in a background goroutine with context-based cancellation
- No need to check if already running (started once, main() only executes once)
- Use `context.Context` for graceful shutdown

**Implementation**:

- Scheduler `Start()` method launches a goroutine that:
  - Runs a ticker loop (e.g., every 30 seconds)
  - Checks `ctx.Done()` to detect shutdown signal
  - Stops gracefully when context is cancelled
- In `main.go` or `server.New()`:
  - Create scheduler with context
  - Call `scheduler.Start(ctx)` once during initialization
  - Pass same context to `server.Shutdown()` for coordinated shutdown
- Optional: Use `sync.Once` or simple bool flag for defensive programming (prevents accidental double-start)

**Alternatives considered**:

- Check if running before start - Unnecessary since main() only runs once, adds complexity
- Mutex-based state tracking - Overkill for single-start pattern
- Multiple start attempts - Not needed, scheduler starts once per server instance

### Decision: Stop existing process on re-deployment

**Rationale**:

- Prevents multiple instances of same process
- Ensures new version starts cleanly
- Uses stored PID to identify process to stop

**Implementation**:

1. During deployment, if PROCESS=true and function exists:
   - Query database for existing PID
   - If PID exists, send SIGTERM to process
   - Wait briefly for graceful shutdown
   - If still running, send SIGKILL
   - Clear PID in database
2. Deploy new version
3. Start new process
4. Store new PID

**Alternatives considered**:

- Allow multiple instances - Could cause conflicts, resource issues
- Soft stop (wait indefinitely) - Could block deployment if process hangs

### Decision: Use MAX_PROCESS_TRY environment variable for restart limit (server-level)

**Rationale**:

- Server-level configuration provides consistent policy across all processes
- Prevents infinite restart loops
- Simple integer comparison
- Default value if not set (e.g., 10)
- No need to store per-function (applies globally)

**Configuration**:

- Environment variable: `MAX_PROCESS_TRY` (integer) in server configuration
- Read from server environment variables (like other server configs)
- Default: 10 if not set
- Applied globally to all long-running processes
- Scheduler reads `MAX_PROCESS_TRY` from server configuration when checking restart limits

**Alternatives considered**:

- Per-function configuration - More complex, requires storage, may not be needed
- Hard-coded limit - Less flexible
- Stored in environment table - Unnecessary complexity, global limit is sufficient
- Exponential backoff - More complex, may not be needed initially

## Risks / Trade-offs

### Risk: Process crashes immediately after start (restart loop)

**Mitigation**:

- restart_count limits restart attempts
- Log errors clearly to help diagnose issues
- Full binary validation catches most issues before start

### Risk: PID reuse (zombie processes)

**Impact**:

- Old PID might be reused by different process
- Scheduler might kill wrong process

**Mitigation**:

- Check process name/command in addition to PID (future enhancement)
- Accept risk for now - PID reuse is rare in practice
- Clear PID on deployment to reset state

### Risk: Process hangs (doesn't respond to SIGTERM)

**Impact**:

- Deployment might be delayed waiting for process to stop

**Mitigation**:

- Use timeout for graceful shutdown (e.g., 5 seconds)
- Force kill with SIGKILL after timeout
- Log warning if force kill is needed

### Risk: Scheduler overhead with many processes

**Impact**:

- Periodic checks might consume resources
- Database queries for all processes

**Mitigation**:

- Use reasonable check interval (30 seconds default)
- Optimize database query (index on pid column)
- Consider batching checks if scale becomes issue

### Risk: Race condition between scheduler and deployment

**Impact**:

- Scheduler might restart process while deployment is stopping it

**Mitigation**:

- Clear PID in database before stopping process
- Scheduler checks PID existence before attempting restart
- Accept brief race window (process will be restarted on next scheduler run)

## Migration Plan

No migration needed - new columns are optional (nullable):

- Existing functions continue to work without PID or restart_count
- Only functions with PROCESS=true will use these columns
- Database can be dropped and recreated (as user mentioned)

## Testing Strategy

### Process Runner Tests

- Unit tests: Mock database, verify PID storage
- Integration tests: Real process spawning, verify PID capture
- Error handling: Test binary validation failures
- Process stopping: Test SIGTERM/SIGKILL behavior

### Scheduler Tests

- Unit tests: Mock database and process checks
- Integration tests: Real process monitoring, restart behavior
- Restart limit: Verify MAX_PROCESS_TRY enforcement
- Edge cases: PID reuse, zombie processes

### Deployment Integration Tests

- Deploy with PROCESS=true, verify process starts
- Re-deploy, verify old process stops and new starts
- Deploy without PROCESS=true, verify no process started
- Binary validation failures prevent process start

## Open Questions

None - all requirements clarified with user.
