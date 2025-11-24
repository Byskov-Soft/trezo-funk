## Context

The funk execution endpoint needs to efficiently execute deployed functions while minimizing database load through binary caching. Functions are stored in PostgreSQL as BYTEA, and each function has associated environment variables. The endpoint must handle dynamic function execution with proper isolation and error handling. Binary files accumulate over time as functions are updated, so cleanup is needed to prevent disk space issues.

## Goals / Non-Goals

- Goals:

  - Execute functions by name via HTTP POST
  - Cache binaries on filesystem to avoid repeated database queries
  - Inject environment variables into execution environment
  - Accept text/JSON payload in POST request body and create JSON file for function input
  - Pass JSON file path as command-line argument to binary
  - Ensure binaries are refreshed when functions are updated
  - Clean up old binary files (keep only latest) after execution

- Non-Goals:
  - Function timeout management (not implemented in initial version)
  - Concurrent execution limits (can be added later)
  - Immediate cleanup (cleanup is deferred to not block response)

## Decisions

- Decision: Use JSON file for payload delivery, created from POST request body

  - Rationale: POST request body contains text/JSON payload (not file upload). Server creates JSON file from request body and passes file path as argument. This approach is more robust for large payloads, avoids shell escaping issues, and is a common pattern for serverless functions.
  - Implementation: POST request body (text/JSON) is read and written to `/tmp/trezo-funk/<id>-<update-time>.json`, and the file path is passed as a command-line argument to the binary (e.g., `<binary> /tmp/trezo-funk/<id>-<update-time>.json`)
  - Alternatives considered: Passing entire payload as command-line argument (rejected due to size limits and escaping complexity), hardcoded file path in binary (rejected due to lack of flexibility)

- Decision: Cache binary files using pattern `/tmp/trezo-funk/<id>-<update-time>`

  - Rationale: Including update time in filename ensures cache invalidation when function is updated. Using ID ensures uniqueness. Filesystem caching reduces database load for frequently executed functions.
  - Alternatives considered: In-memory caching (rejected due to memory constraints for large binaries), no caching (rejected due to performance)

- Decision: Store payload in separate JSON file alongside binary and pass file path as argument

  - Rationale: Keeps binary and payload separate, allows binary to be reused across invocations with different payloads. JSON format is standard and easy to parse. Passing file path as argument provides flexibility and makes the payload location explicit to the binary.
  - File pattern: `/tmp/trezo-funk/<id>-<update-time>.json`
  - Binary invocation: `<binary> /tmp/trezo-funk/<id>-<update-time>.json` (file path passed as first argument)

- Decision: Execute binary directly (not through shell)

  - Rationale: Direct execution provides better security (no shell injection risk) and matches the pattern in test.go. Environment variables are set via `exec.Cmd.Env` field. Command-line arguments (including JSON file path) are passed via `exec.Cmd.Args`.

- Decision: Capture and return STDOUT from function execution

  - Rationale: Function output should be returned to the client. This matches the pattern in test.go which captures STDOUT. For now, we capture STDOUT only (STDERR can be added later if needed).
  - Implementation: Use `exec.Cmd.Output()` or `exec.Cmd.CombinedOutput()` to capture STDOUT and return it in the HTTP response body.

- Decision: Defer binary cleanup after response is sent
  - Rationale: Cleanup should not block the HTTP response. Using Go's `defer` or goroutine allows response to be sent immediately while cleanup happens asynchronously. Only the latest binary (by update time) is kept for each function ID.
  - Implementation: After sending HTTP response, cleanup function runs to identify all binaries matching pattern `/tmp/trezo-funk/<id>-*` and removes all except the one with the latest update time.

## Risks / Trade-offs

- Risk: Binary files accumulate in `/tmp/trezo-funk/` directory

  - Mitigation: Deferred cleanup removes old binaries after each execution, keeping only the latest version per function.

- Risk: Race condition when function is updated while being executed

  - Mitigation: Update time check happens before execution. If function is updated during execution, next invocation will use new binary. This is acceptable behavior.

- Risk: Large payloads in JSON file

  - Mitigation: Request body size can be limited (similar to deploy endpoint's 100MB limit). JSON file is temporary and cleaned up after execution (or left for system cleanup).

- Risk: Cleanup failure doesn't affect response

  - Mitigation: Cleanup runs in deferred/goroutine context, so failures are logged but don't impact the HTTP response. This is acceptable as cleanup is best-effort.

- Trade-off: Filesystem caching vs database queries
  - Chosen: Filesystem caching for performance. Database queries only when binary missing or function updated.

## Migration Plan

- No migration needed - this is a new endpoint
- Existing deployed functions will work immediately once endpoint is implemented

## Decisions Made

- STDOUT capture: Yes, capture and return STDOUT from function execution (matches test.go pattern)
- Execution timeouts: No, not implemented in initial version (can be added later if needed)
