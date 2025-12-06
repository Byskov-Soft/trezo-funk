## 1. Implementation

- [x] 1.1 (Removed - pool size is fixed, not configurable)

- [x] 1.2 Create InternalKeyManager service

  - Create `internal/server/service/internalkeymanager/internalkeymanager.go`
  - Define `InternalKeyManager` struct with mutex-protected key pool
  - Implement `New()` constructor that initializes pool with fixed size of 50 keys
  - Implement key generation (64-character hex, cryptographically secure)
  - Implement `GetKey(functionID, functionName)` method that:
    - Checks if there's a locked key for the given function ID/name
    - If found, removes it and generates a new unlocked key to replace it (maintains pool size)
    - Returns the oldest available unlocked key
    - Locks the key and associates it with function ID/name
  - Implement `ReleaseKey(key)` method that unlocks a key
  - Implement method to find and remove locked key by function ID/name
  - Store function ID/name with locked keys for debugging and cleanup
  - Follow existing service patterns (similar to ProcessRunner, FunctionRunner)

- [x] 1.3 Initialize InternalKeyManager service in server startup

  - Update `cmd/server/main.go` to create InternalKeyManager (no configuration needed, fixed size)
  - Pass InternalKeyManager to ProcessRunner constructor
  - Update `internal/server/server.go` to accept and pass InternalKeyManager to FunctionRunner

- [x] 1.4 Inject INTERNAL_KEY in function execution

  - Update `internal/server/service/runner/runner.go`
  - Add `InternalKeyManager` field to `FunctionRunner` struct
  - Update `NewFunctionRunner()` to accept InternalKeyManager parameter
  - Modify `executeFunction()` to get key from InternalKeyManager before execution
  - Add `INTERNAL_KEY` to environment variables map
  - Release key after execution completes (use defer for cleanup)

- [x] 1.5 Inject INTERNAL_KEY in long-running process execution

  - Update `internal/server/service/processrunner/processrunner.go`
  - Add `InternalKeyManager` field to `ProcessRunner` struct
  - Update `New()` constructor to accept InternalKeyManager parameter
  - Modify `StartProcess()` to check if `PROCESS=true` is in envVars parameter
  - If `PROCESS=true`, use InternalKeyManager to get key (which handles orphaned key cleanup)
  - Add `INTERNAL_KEY` to environment variables
  - Store key reference for later release
  - In the goroutine that waits for process exit (`cmd.Wait()`), release the key after process exits
  - Key remains locked while process is running
  - Note: InternalKeyManager.GetKey() handles orphaned key cleanup, then returns oldest unlocked key

- [x] 1.6 Update `BuildCommandEnvironment` if needed
  - Review `internal/utils/env.go` to ensure it properly handles INTERNAL_KEY
  - No changes expected, but verify integration

## 2. Testing

- [x] 2.1 Unit tests for key pool management

  - Test pool initialization with different sizes
  - Test key generation (format, uniqueness)
  - Test concurrent key allocation (thread safety)
  - Test key locking and unlocking
  - Test key release after use

- [x] 2.2 Integration tests for INTERNAL_KEY injection

  - Test that INTERNAL_KEY is present in function execution environment
  - Test that INTERNAL_KEY is present in process execution environment
  - Test that keys are released after function execution
  - Test that different function executions get different keys

- [x] 2.3 E2E tests for INTERNAL_KEY availability
  - Deploy a function that reads INTERNAL_KEY from environment
  - Execute function and verify INTERNAL_KEY is available
  - Verify INTERNAL_KEY format (64-character hex)

## 3. Documentation

- [x] 3.1 Update function execution documentation

  - Document that `INTERNAL_KEY` is automatically available to all functions
  - Add note about function-to-function calls (future use case)
  - Note: Pool size is fixed at 50 keys (not configurable)

- [x] 3.2 Update function execution documentation
  - Document that `INTERNAL_KEY` is automatically available to all functions
  - Add note about function-to-function calls (future use case)
