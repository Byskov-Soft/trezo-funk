## ADDED Requirements

### Requirement: Function Deletion Endpoint

The application SHALL provide a DELETE endpoint at `/api/funk/<function-name>` for removing deployed functions and their associated data.

#### Scenario: Successful function deletion

- **WHEN** DELETE request is made to `/api/funk/<function-name>` with a valid function name that exists in the database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** function record is deleted from database
- **AND** all environment variables associated with the function are deleted via CASCADE
- **AND** all cached binary files matching pattern `/tmp/trezo-funk/<id>-*` are deleted from filesystem
- **AND** all cached JSON payload files matching pattern `/tmp/trezo-funk/<id>-*.json` are deleted from filesystem

#### Scenario: Idempotent deletion behavior

- **WHEN** DELETE request is made to `/api/funk/<function-name>` with a function name that doesn't exist in the database
- **THEN** response status is 200 OK
- **AND** response body is empty
- **AND** no error is returned to client

#### Scenario: Function deletion with filesystem cleanup

- **WHEN** DELETE request is made to `/api/funk/<function-name>` for a function that has cached files
- **THEN** function is deleted from database first
- **AND** filesystem cleanup identifies all files matching pattern `/tmp/trezo-funk/<id>-*` where `id` is the function's database ID
- **AND** all matching binary files are deleted
- **AND** all matching JSON files (with `.json` extension) are deleted
- **AND** files for other functions with similar names are not affected

#### Scenario: Filesystem cleanup failure handling

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **AND** database deletion succeeds
- **AND** filesystem cleanup fails (permission error, file system error)
- **THEN** response status is still 200 OK
- **AND** response body is empty
- **AND** cleanup error is logged
- **AND** deletion is considered successful from client perspective

#### Scenario: Database error during deletion

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **AND** database deletion fails (connection error, query error)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message
- **AND** no filesystem cleanup is attempted

#### Scenario: Handler-Service separation

- **WHEN** DELETE request is made to `/api/funk/<function-name>`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deletion business logic is delegated to a dedicated deletion service
- **AND** handler receives structured result from service and formats HTTP response
- **AND** service handles both database and filesystem operations

#### Scenario: Safe function identification

- **WHEN** DELETE request is made to `/api/funk/test-funk`
- **THEN** only the function named `test-funk` is deleted
- **AND** functions with similar names like `test-funk-two` are not affected
- **AND** filesystem cleanup uses function ID to ensure only files for the deleted function are removed

