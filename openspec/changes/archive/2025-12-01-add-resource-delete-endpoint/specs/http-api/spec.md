## ADDED Requirements

### Requirement: Resource Delete Endpoint

The application SHALL provide a DELETE endpoint at `/api/resource/<name>/delete` for removing functions and processes, automatically stopping running processes before deletion.

#### Scenario: Authentication required

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Successful deletion of running process

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a long-running process
- **AND** process is currently running (has non-null PID)
- **THEN** process is stopped first (SIGTERM, then SIGKILL if needed)
- **AND** PID is cleared from database
- **AND** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Successful deletion of stopped process

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a long-running process
- **AND** process is not running (PID is NULL or process doesn't exist)
- **THEN** function record is deleted from database directly (no stop needed)
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Successful deletion of regular function

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists in database as a regular function (not a process)
- **THEN** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Idempotent deletion behavior

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource name does not exist in database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** no error is returned to client

#### Scenario: Process stop failure handling

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** resource exists as a running process
- **AND** process stop fails (process not found, permission error)
- **THEN** stop error is logged
- **AND** deletion continues (function record and files are still deleted)
- **AND** response status is 200 OK
- **AND** response body is empty

#### Scenario: Database error during deletion

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** database deletion fails (connection error, query error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message
- **AND** no filesystem cleanup is attempted

#### Scenario: Filesystem cleanup failure handling

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **AND** database deletion succeeds
- **AND** filesystem cleanup fails (permission error, file system error)
- **THEN** response status is still 200 OK
- **AND** response body is empty
- **AND** cleanup error is logged
- **AND** deletion is considered successful from client perspective

#### Scenario: Handler-Service separation

- **WHEN** DELETE request is made to `/api/resource/<name>/delete`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deletion business logic is delegated to deletion service
- **AND** process stopping logic is delegated to process management service
- **AND** handler receives structured result from service and formats HTTP response

