## ADDED Requirements

### Requirement: File Upload Endpoint

The application SHALL provide a POST endpoint at `/api/upload` for uploading files that can be processed by deployed handler functions.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/upload`
- **AND** authentication is enabled
- **THEN** request must include valid JWT token in `Authorization: Bearer <token>` header
- **AND** request fails with 401 Unauthorized if authentication fails
- **AND** JWT authentication is used (not API key authentication)

#### Scenario: Multipart form data upload

- **WHEN** POST request is made to `/api/upload` with multipart/form-data
- **THEN** request must include `file` form field containing the uploaded file
- **AND** request must include `handler` form field containing the name of the handler function
- **AND** request may include optional `RUN_METHOD` form field (values: "sync" or "async", defaults to "sync" if not provided)

#### Scenario: Handler function validation before upload

- **WHEN** POST request is made to `/api/upload` with handler function name
- **THEN** system queries database to verify handler function exists
- **AND** if handler function doesn't exist, request fails with 400 Bad Request
- **AND** error response indicates handler function not found
- **AND** file is not uploaded if handler function doesn't exist

#### Scenario: File storage

- **WHEN** file is successfully uploaded
- **THEN** file is saved to `/uploads` directory
- **AND** original filename is preserved
- **AND** `/uploads` directory is created if it doesn't exist
- **AND** file permissions allow read access

#### Scenario: Synchronous handler execution

- **WHEN** POST request is made to `/api/upload` with `RUN_METHOD=sync` (or RUN_METHOD not provided)
- **AND** file is successfully uploaded
- **THEN** handler function is executed with file path as argument
- **AND** file path is passed as JSON payload: `{ "data": { "file_path": "/uploads/<filename>" } }`
- **AND** request waits for handler function execution to complete
- **AND** response contains handler function output (same format as `/api/funk` endpoint)
- **AND** response status is 200 OK on success
- **AND** response status is 500 Internal Server Error if handler execution fails

#### Scenario: Asynchronous handler execution

- **WHEN** POST request is made to `/api/upload` with `RUN_METHOD=async`
- **AND** file is successfully uploaded
- **THEN** handler function is executed in background goroutine
- **AND** file path is passed as JSON payload: `{ "data": { "file_path": "/uploads/<filename>" } }`
- **AND** request returns immediately after file upload (does not wait for handler execution)
- **AND** response contains `{ "status": "success" }` with 200 OK status
- **AND** handler execution errors are logged but don't affect response

#### Scenario: Asynchronous execution error response

- **WHEN** POST request is made to `/api/upload` with `RUN_METHOD=async`
- **AND** file upload fails
- **THEN** response contains `{ "status": "error", "message": "<error-message>" }`
- **AND** response status is appropriate error code (400, 500, etc.)

#### Scenario: File upload errors

- **WHEN** file upload fails (filesystem error, permission error, etc.)
- **THEN** response status is 500 Internal Server Error
- **AND** response contains error message indicating upload failure
- **AND** no file is saved if upload fails
