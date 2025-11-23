## ADDED Requirements

### Requirement: Deploy Endpoint

The application SHALL provide a POST endpoint at `/api/deploy` for uploading function binaries and environment variables to the database.

#### Scenario: Successful deployment of new function

- **WHEN** POST request is made to `/api/deploy` with valid multipart form data containing:
  - A binary file in the "file" field
  - A "name" field with function name
  - An optional "description" field
  - An "env" field containing JSON object with environment variables
- **THEN** response status is 201 Created
- **AND** function binary is stored in database `function` table
- **AND** environment variables are stored in database `environment` table
- **AND** response body contains JSON with function ID and metadata

#### Scenario: Successful replacement of existing function

- **WHEN** POST request is made to `/api/deploy` with a function name that already exists in the database
- **THEN** response status is 200 OK
- **AND** existing function record is updated with new binary and updated_at timestamp
- **AND** all existing environment variables for the function are deleted
- **AND** new environment variables from request are inserted
- **AND** function ID remains unchanged

#### Scenario: Request validation failure

- **WHEN** POST request is made to `/api/deploy` with invalid or missing required fields
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message describing validation failures
- **AND** no database changes are made

#### Scenario: Missing binary file

- **WHEN** POST request is made to `/api/deploy` without a binary file in the "file" field
- **THEN** response status is 400 Bad Request
- **AND** response body contains error message indicating missing file
- **AND** no database changes are made

#### Scenario: Empty binary file

- **WHEN** POST request is made to `/api/deploy` with an empty binary file (size 0)
- **THEN** response status is 400 Bad Request
- **AND** response body contains error message indicating empty file
- **AND** no database changes are made

#### Scenario: Request size limit exceeded

- **WHEN** POST request is made to `/api/deploy` with request body exceeding 100 MB
- **THEN** request is rejected before processing
- **AND** response status is 413 Request Entity Too Large or 400 Bad Request
- **AND** no database changes are made

#### Scenario: Invalid environment variables JSON

- **WHEN** POST request is made to `/api/deploy` with malformed JSON in the "env" field
- **THEN** response status is 400 Bad Request
- **AND** response body contains error message indicating invalid JSON
- **AND** no database changes are made

#### Scenario: Database error during deployment

- **WHEN** POST request is made to `/api/deploy` with valid data but database operation fails
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains error message
- **AND** database transaction is rolled back (no partial updates)

#### Scenario: Multipart form parsing

- **WHEN** POST request is made to `/api/deploy` with Content-Type `multipart/form-data`
- **THEN** request body is parsed as multipart form
- **AND** binary file is extracted from "file" field
- **AND** metadata fields (name, description, env) are extracted from form values

#### Scenario: Function name validation

- **WHEN** POST request is made to `/api/deploy` with function name that fails validation rules
- **THEN** response status is 400 Bad Request
- **AND** response body contains validation error for name field
- **AND** validation uses go-playground/validator library

