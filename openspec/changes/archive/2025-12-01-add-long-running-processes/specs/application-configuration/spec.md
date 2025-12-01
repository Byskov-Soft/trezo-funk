## ADDED Requirements

### Requirement: Process Restart Limit Configuration

The application SHALL support configuration of the maximum number of process restart attempts via server-level environment variable.

#### Scenario: MAX_PROCESS_TRY environment variable

- **WHEN** application starts
- **THEN** `MAX_PROCESS_TRY` environment variable is read from server configuration
- **AND** value is parsed as integer
- **AND** if not set, default value of 10 is used
- **AND** configuration value is available to scheduler service

#### Scenario: MAX_PROCESS_TRY validation

- **WHEN** `MAX_PROCESS_TRY` environment variable is set
- **THEN** value must be a valid positive integer
- **AND** if value is invalid (non-numeric, negative, zero), default value of 10 is used
- **AND** warning is logged if invalid value is provided

#### Scenario: MAX_PROCESS_TRY usage

- **WHEN** scheduler checks if process should be restarted
- **THEN** scheduler compares process `restart_count` against server `MAX_PROCESS_TRY` configuration value
- **AND** if `restart_count < MAX_PROCESS_TRY`, process is restarted
- **AND** if `restart_count >= MAX_PROCESS_TRY`, process restart is skipped
- **AND** same `MAX_PROCESS_TRY` limit applies to all long-running processes

#### Scenario: MAX_PROCESS_TRY documentation

- **WHEN** `.env-example` file is examined
- **THEN** `MAX_PROCESS_TRY` variable is documented with description
- **AND** default value is indicated
- **AND** usage context is explained (server-level configuration for all processes)

