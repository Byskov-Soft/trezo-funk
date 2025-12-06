## Context

Functions need to call other functions securely without exposing management API keys. This requires a system that:

- Provides temporary keys to function executions
- Tracks which keys are in use
- Manages key lifecycle (allocation, release)
- Maintains a pool of available keys for performance

## Goals / Non-Goals

### Goals

- Provide automatic `INTERNAL_KEY` injection to all function executions
- Maintain a pool of keys for efficient allocation
- Thread-safe key management for concurrent function executions
- Track key assignments for debugging and future cleanup
- Configurable pool size via environment variable

### Non-Goals

- Key validation when calling internal functions (separate proposal)
- Key rotation or expiration (keys are single-use per execution)
- Persistent key storage (keys are in-memory only)
- Key revocation during execution (keys are released after execution completes)

## Decisions

### Decision: In-Memory Key Pool

- **What**: Keys are stored in memory with mutex protection
- **Why**: Fast access, no database overhead, keys are temporary and don't need persistence
- **Alternatives considered**:
  - Database storage: Too slow for frequent allocations
  - File-based storage: Unnecessary complexity, same performance concerns

### Decision: Lock/Unlock State Tracking

- **What**: Each key has locked/unlocked state and stores assigned function name/ID
- **Why**: Enables debugging, future cleanup of orphaned keys, and prevents double-allocation
- **Alternatives considered**:
  - No state tracking: Would make debugging difficult
  - Only locked/unlocked: Missing function assignment makes cleanup harder

### Decision: Key Release After Execution

- **What**: Key is unlocked after function execution completes (success or failure). For long-running processes (`PROCESS=true`), key remains locked until process exits.
- **Why**: Regular functions complete quickly, so keys can be released immediately. Long-running processes need the key for their entire lifetime.
- **Alternatives considered**:
  - Always release immediately: Would break long-running processes that need the key
  - Key rotation: Unnecessary complexity for current use case
  - Key expiration: Adds complexity without clear benefit

### Decision: Cleanup Orphaned Keys Before Process Start

- **What**: When starting a process (initial start, restart after crash, or server startup), first check if there's a locked key already associated with that function ID/name. If found, remove it from the pool and generate a new unlocked key to replace it (maintaining pool size). Then get the oldest unlocked key from the pool as usual.
- **Why**:
  - Handles orphaned keys from server restarts (processes that were running before restart may have had locked keys)
  - Handles race conditions where a process crashed but cleanup goroutine hasn't released the key yet
  - Ensures pool doesn't accumulate stale locked keys
  - Maintains pool size by replacing removed keys with new ones
  - Then uses standard allocation logic (oldest unlocked key) for consistency
- **Alternatives considered**:
  - Always get fresh key without checking: Would leave orphaned keys in pool
  - Reuse existing locked key: Security risk if old key is still valid
  - Just remove without replacement: Would shrink pool over time

### Decision: Fixed Pool Size

- **What**: Fixed pool size of 50 keys (not configurable)
- **Why**:
  - Server is not high-traffic (most requests are user-initiated)
  - Fixed size simplifies implementation and configuration
  - 50 keys is sufficient for typical concurrent execution load
  - No need for runtime configuration complexity
- **Alternatives considered**:
  - Configurable via environment variable: Unnecessary complexity for low-traffic server
  - Dynamic sizing: Unnecessary complexity for current use case

### Decision: Key Generation (64-character hex)

- **What**: Cryptographically secure random strings, 64 characters, hexadecimal encoding
- **Why**: Sufficient entropy for security, readable format for debugging
- **Alternatives considered**:
  - Shorter keys: Less entropy
  - Base64 encoding: Slightly more compact but less readable

### Decision: InternalKeyManager Service

- **What**: Create an `InternalKeyManager` service in `internal/server/service/internalkeymanager/` following the existing service pattern
- **Why**:
  - Key pool is stateful (maintains pool, tracks locked/unlocked keys) - services handle stateful components
  - Needs to be initialized on server startup with configuration
  - Needs to be shared across multiple services (FunctionRunner, ProcessRunner)
  - Follows existing service pattern (ProcessRunner, FunctionRunner, DeploymentService)
  - Services are testable with interfaces and dependency injection
  - Matches codebase architecture where services are in `internal/server/service/`
- **Alternatives considered**:
  - Utility in `internal/utils/`: Utilities are stateless helper functions, key pool is stateful
  - Auth package: Key management is not authentication, it's a service for function execution
  - Global singleton: Breaks testability and dependency injection patterns

## Risks / Trade-offs

- **Risk**: Key pool exhaustion under high concurrency
  - **Mitigation**: Fixed pool size of 50 is sufficient for typical concurrent execution load (server is not high-traffic)
- **Risk**: Memory usage with large pool sizes
  - **Mitigation**: Each key is ~64 bytes, even 1000 keys is negligible memory
- **Risk**: Orphaned keys if function crashes
  - **Mitigation**: For regular functions, keys are released after execution completes (via defer). For processes, keys are released when process exits (handled by process cleanup goroutine). Future proposal can add timeout-based cleanup for stuck processes.
- **Trade-off**: In-memory keys are lost on server restart
  - **Acceptable**: Keys are temporary and new pool is created on startup

## Migration Plan

No migration needed - this is a new feature that doesn't affect existing functionality. Functions can optionally use the `INTERNAL_KEY` environment variable, but existing functions continue to work without changes.

## Open Questions

None - all design decisions have been made. Key rotation and expiration are not needed since keys are secure in memory and only used during function execution.
