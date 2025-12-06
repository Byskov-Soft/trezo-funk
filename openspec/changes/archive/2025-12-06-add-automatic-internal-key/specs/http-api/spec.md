## MODIFIED Requirements

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** `INTERNAL_KEY` environment variable is automatically injected with a key from the internal key pool
- **AND** environment variables are set in the execution environment before running the binary
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 VAR2=VALUE2 INTERNAL_KEY=<key> <binary> /tmp/trezo-funk/<id>-<update-time>.json`)
- **AND** `INTERNAL_KEY` is released back to the pool after function execution completes (success or failure)

#### Scenario: INTERNAL_KEY automatic injection for all functions

- **WHEN** POST request is made to `/api/funk/<function-name>` for any function (user function or internal function)
- **THEN** `INTERNAL_KEY` environment variable is automatically injected regardless of function type
- **AND** key is obtained from the internal key pool before execution
- **AND** key is locked in the pool and associated with the function ID and name
- **AND** key is available to the function during execution
- **AND** key is unlocked and released back to the pool after execution completes

#### Scenario: INTERNAL_KEY format

- **WHEN** `INTERNAL_KEY` is injected into function execution
- **THEN** key is a 64-character hexadecimal string
- **AND** key is cryptographically secure random value
- **AND** key format is consistent across all function executions

#### Scenario: INTERNAL_KEY for long-running processes

- **WHEN** long-running process is started (via deployment with `PROCESS=true` or via `/api/process/{function-name}/start`)
- **THEN** system detects `PROCESS=true` in environment variables
- **AND** `INTERNAL_KEY` environment variable is automatically injected into the process environment
- **AND** a fresh unlocked key is obtained from the internal key pool before process start
- **AND** key is locked in the pool and associated with the function ID and name
- **AND** key is available to the process throughout its execution
- **AND** key remains locked (not released) while process is running
- **AND** key is released when process exits (handled by process cleanup goroutine that waits for process termination)

#### Scenario: INTERNAL_KEY for process restarts by scheduler

- **WHEN** scheduler detects a crashed process or a stopped process on server startup
- **AND** scheduler restarts the process
- **THEN** system checks if there's a locked key already associated with that function ID/name
- **AND** if locked key is found, it is removed from the pool and replaced with a new unlocked key
- **AND** system then obtains the oldest available unlocked key from the pool
- **AND** new key is locked and associated with the function ID and name
- **AND** new process receives the new key as `INTERNAL_KEY` environment variable

