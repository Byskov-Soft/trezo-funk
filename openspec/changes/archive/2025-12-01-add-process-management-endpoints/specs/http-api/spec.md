## ADDED Requirements

### Requirement: Process Start Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/start` for manually starting a long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process start

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function exists in database
- **AND** function is a long-running process (has PROCESS=true or was deployed as process)
- **AND** process is not currently running
- **THEN** response status is 200 OK
- **AND** process is started (binary validation, spawn process, store PID)
- **AND** restart_count is reset to 0 (fresh start)
- **AND** MAX_PROCESS_TRY limit is bypassed (manual start only attempts once)
- **AND** response body contains JSON with process status

#### Scenario: Process already running

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** process is already running (has non-null PID and process exists)
- **THEN** response status is 409 Conflict
- **AND** response body contains JSON error message indicating process is already running

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** function exists but is not a long-running process (no PROCESS=true, no binary)
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

#### Scenario: Start failure handling

- **WHEN** POST request is made to `/api/process/{function-name}/start`
- **AND** process start fails (binary validation fails, spawn fails)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message with details

### Requirement: Process Stop Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/stop` for stopping a running long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process stop

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function exists in database
- **AND** process is currently running (has non-null PID)
- **THEN** response status is 200 OK
- **AND** process is stopped (SIGTERM, then SIGKILL if needed)
- **AND** PID is cleared from database
- **AND** restart_count is reset to 0
- **AND** response body contains JSON confirmation

#### Scenario: Process not running

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function exists but process is not running (PID is NULL or process doesn't exist)
- **THEN** response status is 200 OK
- **AND** PID is cleared from database (idempotent)
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/stop`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

### Requirement: Process Disable Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/disable` for disabling a long-running process so the scheduler ignores it.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process disable

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function exists in database
- **AND** function is a long-running process
- **THEN** response status is 200 OK
- **AND** `enabled` column is set to false in database
- **AND** scheduler will no longer monitor or restart this process
- **AND** if process is running, it continues running but won't be restarted if it crashes
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/disable`
- **AND** function exists but is not a long-running process
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

### Requirement: Process Enable Endpoint

The application SHALL provide a POST endpoint at `/api/process/{function-name}/enable` for enabling a disabled long-running process.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful process enable

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function exists in database
- **AND** function is a long-running process
- **THEN** response status is 200 OK
- **AND** `enabled` column is set to true in database
- **AND** scheduler will monitor and restart this process if it crashes
- **AND** response body contains JSON confirmation

#### Scenario: Function not found

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function name does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message

#### Scenario: Non-process function

- **WHEN** POST request is made to `/api/process/{function-name}/enable`
- **AND** function exists but is not a long-running process
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating function is not a process

### Requirement: Status Overview Endpoint

The application SHALL provide a GET endpoint at `/api/status` for retrieving an overview of all deployed functions and processes (and process status).

#### Scenario: Authentication required

- **WHEN** GET request is made to `/api/status`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful overview retrieval

- **WHEN** GET request is made to `/api/status`
- **THEN** response status is 200 OK
- **AND** response body contains JSON array of all functions
- **AND** each function entry includes:
  - `name` (string)
  - `is_process` (boolean) - true if function is a long-running process
  - `process_status` (object or null) - process details if is_process is true, null otherwise
- **AND** process_status object includes:
  - `enabled` (boolean) - whether scheduler monitors this process
  - `restart_count` (integer) - number of automatic restarts
  - `running` (boolean) - whether process is currently running (PID exists and process exists)

#### Scenario: Empty deployment

- **WHEN** GET request is made to `/api/status`
- **AND** no functions are deployed
- **THEN** response status is 200 OK
- **AND** response body contains empty array: `{"functions": []}`

#### Scenario: Mixed functions and processes

- **WHEN** GET request is made to `/api/status`
- **AND** database contains both regular functions and long-running processes
- **THEN** response includes all functions
- **AND** regular functions have `is_process: false` and `process_status: null`
- **AND** process functions have `is_process: true` and detailed `process_status` object

#### Scenario: Database error handling

- **WHEN** GET request is made to `/api/status`
- **AND** database query fails
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message
