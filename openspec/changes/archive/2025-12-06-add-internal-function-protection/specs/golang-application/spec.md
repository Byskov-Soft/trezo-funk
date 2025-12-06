## MODIFIED Requirements

### Requirement: Internal Key Pool Management

The application SHALL provide an internal key pool management component for secure function-to-function communication.

#### Scenario: InternalKeyManager service structure

- **WHEN** InternalKeyManager service is examined
- **THEN** service exists in `internal/server/service/internalkeymanager/internalkeymanager.go`
- **AND** service follows existing service patterns (similar to ProcessRunner, FunctionRunner)
- **AND** service provides thread-safe key pool management
- **AND** service initializes pool with fixed size of 50 keys on creation via `New()` constructor
- **AND** service generates cryptographically secure random keys

#### Scenario: Key pool initialization

- **WHEN** InternalKeyManager service is created
- **THEN** pool is initialized with fixed size of 50 keys (not configurable)
- **AND** all keys are initially unlocked and available for allocation
- **AND** each key is a 64-character hexadecimal string
- **AND** keys are generated using cryptographically secure random number generation

#### Scenario: Key allocation

- **WHEN** key is requested from the pool for function execution
- **THEN** component returns the oldest available unlocked key
- **AND** key is locked (marked as in use)
- **AND** key is associated with the function ID and function name
- **AND** locked key cannot be allocated to another function execution

#### Scenario: Orphaned key detection

- **WHEN** key is requested for a function ID/name
- **THEN** component checks if there's already a locked key associated with that function ID/name
- **AND** if locked key is found, it is identified as potentially orphaned
- **AND** orphaned key can be removed and replaced with a new unlocked key

#### Scenario: Key cleanup before process start

- **WHEN** process is started (initial start, restart after crash, or server startup)
- **THEN** system checks if there's a locked key already associated with that function ID/name
- **AND** if locked key is found, it is removed from the pool
- **AND** a new unlocked key is generated and added to the pool (maintaining pool size)
- **AND** system then gets the oldest available unlocked key from the pool
- **AND** that key is locked and associated with the function ID/name

#### Scenario: Key release for regular functions

- **WHEN** regular function execution completes (success or failure)
- **THEN** key is unlocked and released back to the pool
- **AND** key becomes available for future allocations
- **AND** function association is cleared from the key

#### Scenario: Key removal and replacement

- **WHEN** locked key is removed from pool (e.g., orphaned key cleanup)
- **THEN** a new unlocked key is generated
- **AND** new key is added to the pool
- **AND** pool size is maintained (removed key is replaced, not just deleted)

#### Scenario: Key release for long-running processes

- **WHEN** long-running process is started with `PROCESS=true`
- **THEN** key remains locked while process is running
- **AND** key is not released immediately after process start
- **WHEN** process exits (normal exit or crash)
- **THEN** key is unlocked and released back to the pool
- **AND** key becomes available for future allocations
- **AND** function association is cleared from the key

#### Scenario: Thread-safe key management

- **WHEN** multiple function executions request keys concurrently
- **THEN** key pool operations are protected by mutex
- **AND** no two executions receive the same key simultaneously
- **AND** key allocation and release operations are atomic

#### Scenario: Key pool lifecycle

- **WHEN** server starts
- **THEN** internal key pool is initialized with fixed size
- **AND** pool is available to function runner and process runner services
- **AND** pool persists for the lifetime of the server process

#### Scenario: Key format and security

- **WHEN** key is generated
- **THEN** key is exactly 64 characters long
- **AND** key contains only hexadecimal characters (0-9, a-f)
- **AND** key is generated using cryptographically secure random number generation
- **AND** keys are unique within the pool

#### Scenario: Key validation for internal function calls

- **WHEN** `ValidateKey(key string) (bool, error)` is called with a key string
- **THEN** method searches the key pool for a matching key
- **AND** if key is not found in pool, method returns `false, nil` (key is invalid)
- **AND** if key is found but is unlocked, method returns `false, nil` (key is suspicious, may have been leaked)
- **AND** if key is found and is locked, method returns `true, nil` (key is valid)
- **AND** if key is valid (locked), method removes the key from the pool
- **AND** method generates a new unlocked key and adds it to the pool (maintaining pool size)
- **AND** key validation is thread-safe (protected by mutex)

#### Scenario: Key consumption on validation

- **WHEN** key is validated for an internal function call and is found to be valid (locked)
- **THEN** validated key is removed from the pool
- **AND** a new unlocked key is generated and added to the pool
- **AND** pool size is maintained (removed key is replaced)
- **AND** key cannot be reused after validation


