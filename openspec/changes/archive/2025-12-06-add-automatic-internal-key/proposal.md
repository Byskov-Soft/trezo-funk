# Change: Add Automatic Internal Key Injection

## Why

Functions need to securely call other functions (especially internal-only functions) without exposing management API keys. To enable function-to-function calls, we need to provide each function execution with an internal key that it can use when making HTTP requests to call other functions.

This change provides the foundation for function-to-function calls by automatically injecting an `INTERNAL_KEY` environment variable into all function executions. A separate proposal will cover checking and validating these keys when internal functions are called.

## What Changes

- Internal key pool management system that creates a pool of keys on server startup
- Keys are cryptographically secure random strings (64-character hex)
- Keys stored in memory with thread-safe access (mutex-protected)
- Each key has a locked/unlocked state to track if it's currently in use by a running function
- When a key is locked, store both the key and the function name/ID it's assigned to for debugging and future cleanup
- Key lifecycle: get unlocked key → lock it → inject as INTERNAL_KEY → function executes → release key
- ALL functions (both user functions and internal functions) receive INTERNAL_KEY as an environment variable automatically at execution time
- Fixed pool size of 50 keys (not configurable, sufficient for typical concurrent execution load)

## Impact

- Affected specs:
  - `http-api` - Automatic `INTERNAL_KEY` injection for all function executions
  - `golang-application` - New InternalKeyManager service for key pool management
- Affected code:
  - `internal/server/service/runner/runner.go` - Inject `INTERNAL_KEY` before function execution
  - `internal/server/service/processrunner/processrunner.go` - Inject `INTERNAL_KEY` for long-running processes
  - New service: `internal/server/service/internalkeymanager/internalkeymanager.go` - InternalKeyManager service for key pool management
  - `cmd/server/main.go` - Initialize InternalKeyManager service on startup and pass to services
  - `internal/server/server.go` - Pass InternalKeyManager to FunctionRunner
- Breaking changes: None - this only adds an optional environment variable that functions can use
