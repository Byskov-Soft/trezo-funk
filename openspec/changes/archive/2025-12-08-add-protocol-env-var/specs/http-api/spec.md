## MODIFIED Requirements

### Requirement: Funk Execution Endpoint

The application SHALL provide a POST endpoint at `/api/funk/<function-name>` for executing deployed functions by name.

#### Scenario: Environment variable injection

- **WHEN** POST request is made to `/api/funk/<function-name>`
- **THEN** all environment variables associated with the function are retrieved from database
- **AND** environment variables are set in the execution environment before running the binary
- **AND** `PROTOCOL` environment variable is automatically injected with the protocol value (currently "http")
- **AND** binary is executed with environment variables available and JSON file path as argument (e.g., `VAR1=VALUE1 VAR2=VALUE2 PROTOCOL=http <binary> /tmp/trezo-funk/<id>-<update-time>.json`)

## ADDED Requirements

### Requirement: PROTOCOL Environment Variable Injection

The application SHALL automatically inject a `PROTOCOL` environment variable into all function executions to enable proper URL construction for function-to-function calls.

#### Scenario: PROTOCOL automatic injection for all functions

- **WHEN** POST request is made to `/api/funk/<function-name>` for any function
- **THEN** `PROTOCOL` environment variable is automatically injected regardless of function type
- **AND** protocol value is obtained from the protocol utility function
- **AND** protocol value is available to the function during execution
- **AND** protocol value is currently "http" (will be updated when HTTPS support is added)

#### Scenario: PROTOCOL for long-running processes

- **WHEN** long-running process is started (via deployment with `PROCESS=true` or via `/api/process/{function-name}/start`)
- **THEN** system detects `PROCESS=true` in environment variables
- **AND** `PROTOCOL` environment variable is automatically injected into the process environment
- **AND** protocol value is obtained from the protocol utility function
- **AND** protocol value is currently "http" (will be updated when HTTPS support is added)
- **AND** protocol value remains available for the lifetime of the process
