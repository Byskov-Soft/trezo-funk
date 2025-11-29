## ADDED Requirements

### Requirement: Funk Execution Endpoint E2E Test

The system SHALL provide an end-to-end test for the funk execution endpoint that validates the complete request flow from HTTP request through function execution to HTTP response, including verification that both environment variables and input payload are correctly passed to and read by the function.

#### Scenario: Successful function execution with env vars and payload

- **WHEN** e2e test for funk execution endpoint is executed
- **THEN** test deploys a function with environment variables via `POST /api/deploy`
- **AND** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with JSON body containing "data" field
- **AND** test verifies response status is 200 OK
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON is valid JSON
- **AND** test verifies response JSON contains environment variables that were set during deployment
- **AND** test verifies response JSON contains input payload data from request body
- **AND** test verifies function binary was executed with correct environment variables
- **AND** test verifies function received input payload via JSON file argument

#### Scenario: Function not found e2e test

- **WHEN** e2e test executes function that doesn't exist
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<non-existent-function>`
- **AND** test verifies response status is 404 Not Found
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating function not found

#### Scenario: Missing data field e2e test

- **WHEN** e2e test executes function with request body missing "data" field
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with JSON body without "data" field
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating "data" field is required

#### Scenario: Invalid JSON request body e2e test

- **WHEN** e2e test executes function with invalid JSON request body
- **THEN** test makes real HTTP POST request to `http://localhost:8081/api/funk/<function-name>` with invalid JSON
- **AND** test verifies response status is 400 Bad Request
- **AND** test verifies response Content-Type is application/json
- **AND** test verifies response JSON contains error message indicating request body must be valid JSON

#### Scenario: Binary caching e2e test

- **WHEN** e2e test executes function twice
- **THEN** test deploys function via `POST /api/deploy`
- **AND** test makes first HTTP POST request to `http://localhost:8081/api/funk/<function-name>`
- **AND** test verifies first execution succeeds
- **AND** test makes second HTTP POST request to same function
- **AND** test verifies second execution succeeds
- **AND** test verifies binary file exists in `/tmp/trezo-funk/` directory
- **AND** test verifies binary is reused (not re-fetched from database) on second execution

### Requirement: Function Deletion Endpoint E2E Test

The system SHALL provide an end-to-end test for the function deletion endpoint that validates the complete deletion flow from HTTP request through database deletion and filesystem cleanup to HTTP response.

#### Scenario: Successful function deletion e2e test

- **WHEN** e2e test for deletion endpoint is executed
- **THEN** test deploys a function with environment variables via `POST /api/deploy`
- **AND** test creates cached binary files in `/tmp/trezo-funk/` directory (by executing function or manually creating files)
- **AND** test creates cached JSON files in `/tmp/trezo-funk/` directory
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/funk/<function-name>`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test queries database directly to verify function record is deleted
- **AND** test queries database directly to verify environment variables are deleted (CASCADE)
- **AND** test verifies cached binary files are deleted from filesystem
- **AND** test verifies cached JSON files are deleted from filesystem

#### Scenario: Idempotent deletion e2e test

- **WHEN** e2e test deletes non-existent function
- **THEN** test makes real HTTP DELETE request to `http://localhost:8081/api/funk/<non-existent-function>`
- **AND** test verifies response status is 200 OK
- **AND** test verifies response body is empty
- **AND** test verifies no error is returned

#### Scenario: Deletion with multiple cached files e2e test

- **WHEN** e2e test deletes function with multiple cached files
- **THEN** test deploys function via `POST /api/deploy`
- **AND** test creates multiple binary files matching pattern `/tmp/trezo-funk/<id>-*`
- **AND** test creates multiple JSON files matching pattern `/tmp/trezo-funk/<id>-*.json`
- **AND** test makes real HTTP DELETE request to `http://localhost:8081/api/funk/<function-name>`
- **AND** test verifies all matching binary files are deleted
- **AND** test verifies all matching JSON files are deleted
- **AND** test verifies files for other function IDs are not affected

