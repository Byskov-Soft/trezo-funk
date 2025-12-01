# Change: Add Long-Running Process Support

## Why

The system currently only supports synchronous function execution where the server waits for a response. Users need the ability to deploy long-running processes (e.g., background workers, daemons, web servers) that run continuously and are automatically restarted if they crash. This extends the platform's capabilities beyond request-response functions to support persistent workloads.

## What Changes

- Add `PROCESS=true` config variable detection during deployment to identify long-running processes (not to be stored in the "environment" DB table like other variables)
- Add optional `pid` and `restart_count` columns to the `function` table in the database
- Modify deployment service to start long-running processes immediately after deployment (with full binary validation)
- Stop existing process on re-deployment using stored PID
- Create new process runner service for spawning and managing long-running processes (separate from function execution)
- Implement scheduler to periodically check process health and restart failed processes
- Add `MAX_PROCESS_TRY` server-level environment variable to limit restart attempts and prevent infinite restart loops
- Full binary validation (filesystem checks) for long-running processes before starting

## Impact

- Affected specs: `database-schema`, `http-api`, `golang-application`, `application-configuration`
- Affected code:
  - `internal/database/schema.go` - Add `pid` and `restart_count` columns
  - `internal/database/query.go` - Add methods to update PID and restart_count
  - `internal/server/service/deployer/deployer.go` - Detect PROCESS=true, call process runner
  - `internal/server/service/runner/` - New process runner service for long-running processes
  - `internal/server/service/scheduler/` - New scheduler service for process health monitoring
  - `internal/config/config.go` - Add MAX_PROCESS_TRY configuration
  - `cmd/server/main.go` - Start scheduler on server startup
- No breaking changes to existing function execution behavior
