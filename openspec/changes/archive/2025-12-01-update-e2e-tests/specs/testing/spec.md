## MODIFIED Requirements

### Requirement: Function Deletion Endpoint E2E Test

The system SHALL provide an end-to-end test for the resource deletion endpoint that validates the complete deletion flow from HTTP request through database deletion and filesystem cleanup to HTTP response, including automatic process stopping for running processes.

#### Scenario: Successful function deletion e2e test

- **WHEN** e2e test for deletion endpoint is executed
- **THEN** test deploys a function with environment variables via `POST /api/deploy`
- **AND** test creates cached binary files in `/tmp/trezo-funk/` directory (by executing function or manually creating files)
- **AND** test creates cached JSON files in `/tmp/trezo-funk/` directory
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test queries database directly to verify function record is deleted
- **AND** test queries database directly to verify environment variables are deleted (CASCADE)
- **AND** test verifies cached binary files are deleted from filesystem
- **AND** test verifies cached JSON files are deleted from filesystem

#### Scenario: Idempotent deletion e2e test

- **WHEN** e2e test deletes non-existent function
- **THEN** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<non-existent-function>/delete`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test verifies no error is returned

#### Scenario: Deletion with multiple cached files e2e test

- **WHEN** e2e test deletes function with multiple cached files
- **THEN** test deploys function via `POST /api/deploy`
- **AND** test creates multiple binary files matching pattern `/tmp/trezo-funk/<id>-*`
- **AND** test creates multiple JSON files matching pattern `/tmp/trezo-funk/<id>-*.json`
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies all matching binary files are deleted
- **AND** test verifies all matching JSON files are deleted
- **AND** test verifies files for other function IDs are not affected

#### Scenario: Deletion of running process e2e test

- **WHEN** e2e test deletes a running long-running process
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test verifies process is running (has non-null PID in database)
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/resource/<function-name>/delete`
- **AND** test verifies process is stopped before deletion (SIGTERM, then SIGKILL if needed)
- **AND** test verifies PID is cleared from database
- **AND** test verifies function record is deleted from database
- **AND** test verifies all cached files are deleted from filesystem
- **AND** test verifies response status is 200 OK

## ADDED Requirements

### Requirement: Process Start Endpoint E2E Test

The system SHALL provide an end-to-end test for the process start endpoint that validates manual process starting for long-running processes.

#### Scenario: Successful process start e2e test

- **WHEN** e2e test for process start endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy` (without starting it)
- **AND** test verifies process is not running (PID is NULL or process doesn't exist)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains process status
- **AND** test queries database directly to verify PID is set
- **AND** test verifies process is actually running (process exists in system)

#### Scenario: Process already running e2e test

- **WHEN** e2e test attempts to start an already running process
- **THEN** test deploys a function with `PROCESS=true` via `POST /api/deploy` (process starts automatically)
- **AND** test verifies process is running (has non-null PID)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test verifies response status is 409 Conflict
- **AND** test verifies response JSON contains error message indicating process is already running

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to start process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/start`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to start process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/start` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Stop Endpoint E2E Test

The system SHALL provide an end-to-end test for the process stop endpoint that validates stopping running long-running processes.

#### Scenario: Successful process stop e2e test

- **WHEN** e2e test for process stop endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy` (process starts automatically)
- **AND** test verifies process is running (has non-null PID)
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify PID is cleared
- **AND** test verifies restart_count is reset to 0
- **AND** test verifies process is actually stopped (process no longer exists in system)

#### Scenario: Process not running e2e test

- **WHEN** e2e test attempts to stop a non-running process
- **THEN** test deploys a function with `PROCESS=true` via `POST /api/deploy`
- **AND** test stops the process manually or verifies it's not running
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop`
- **AND** test verifies response status is 200 OK (idempotent)
- **AND** test verifies PID is cleared from database

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to stop process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/stop`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/stop` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Disable Endpoint E2E Test

The system SHALL provide an end-to-end test for the process disable endpoint that validates disabling long-running processes so the scheduler ignores them.

#### Scenario: Successful process disable e2e test

- **WHEN** e2e test for process disable endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test verifies function is a long-running process
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify `enabled` column is set to false
- **AND** test verifies if process is running, it continues running but won't be restarted by scheduler if it crashes

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to disable process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/disable`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to disable process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/disable` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Process Enable Endpoint E2E Test

The system SHALL provide an end-to-end test for the process enable endpoint that validates enabling disabled long-running processes.

#### Scenario: Successful process enable e2e test

- **WHEN** e2e test for process enable endpoint is executed
- **THEN** test deploys a function with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test disables the process via `POST /api/process/<function-name>/disable`
- **AND** test verifies `enabled` column is false in database
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains confirmation
- **AND** test queries database directly to verify `enabled` column is set to true
- **AND** test verifies scheduler will monitor and restart this process if it crashes

#### Scenario: Function not found e2e test

- **WHEN** e2e test attempts to enable process for non-existent function
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<non-existent-function>/enable`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response JSON contains error message

#### Scenario: Non-process function e2e test

- **WHEN** e2e test attempts to enable process for regular function
- **THEN** test deploys a regular function (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable`
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response JSON contains error message indicating function is not a process

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/process/<function-name>/enable` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

### Requirement: Status Overview Endpoint E2E Test

The system SHALL provide an end-to-end test for the status overview endpoint that validates retrieving an overview of all deployed functions and their process status.

#### Scenario: Successful status retrieval with empty deployment e2e test

- **WHEN** e2e test for status endpoint is executed with no functions deployed
- **THEN** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test includes valid `Authorization: Bearer <key>` header
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains empty array: `{"functions": []}`

#### Scenario: Status retrieval with regular functions e2e test

- **WHEN** e2e test retrieves status with regular functions deployed
- **THEN** test deploys one or more regular functions (without `PROCESS=true`) via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains array of functions
- **AND** test verifies each regular function has `is_process: false`
- **AND** test verifies each regular function has `process_status: null`

#### Scenario: Status retrieval with long-running processes e2e test

- **WHEN** e2e test retrieves status with long-running processes deployed
- **THEN** test deploys one or more functions with `PROCESS=true` environment variable via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains array of functions
- **AND** test verifies each process function has `is_process: true`
- **AND** test verifies each process function has `process_status` object (not null)
- **AND** test verifies `process_status` includes `enabled` field (boolean)
- **AND** test verifies `process_status` includes `restart_count` field (integer)
- **AND** test verifies `process_status` includes `running` field (boolean)

#### Scenario: Mixed functions and processes e2e test

- **WHEN** e2e test retrieves status with both regular functions and processes deployed
- **THEN** test deploys both regular functions and long-running processes via `POST /api/deploy`
- **AND** test makes real HTTP GET request to `http://localhost:8081/api/status`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response JSON contains all functions
- **AND** test verifies regular functions have `is_process: false` and `process_status: null`
- **AND** test verifies process functions have `is_process: true` and detailed `process_status` object

#### Scenario: Authentication required e2e test

- **WHEN** e2e test makes request without authentication
- **THEN** test makes real HTTP GET request to `http://localhost:8081/api/status` without `Authorization` header
- **AND** test verifies response status is 401 Unauthorized
- **AND** test verifies response JSON contains `{"error": "unauthorized"}`

