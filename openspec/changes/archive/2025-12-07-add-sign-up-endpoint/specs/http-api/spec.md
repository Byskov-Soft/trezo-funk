## ADDED Requirements

### Requirement: Auth Sign-Up Endpoint

The application SHALL provide a POST endpoint at `/api/auth/sign-up` for user registration.

#### Scenario: No authentication required

- **WHEN** POST request is made to `/api/auth/sign-up`
- **THEN** no authentication is required
- **AND** request is allowed without `Authorization` header

#### Scenario: Successful sign-up execution

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** request body contains valid JSON with registration data in "data" field
- **AND** "sign-up" function exists in database
- **AND** "sign-up" function executes successfully and returns valid JSON
- **THEN** response status is 200 OK
- **AND** response body contains the exact JSON output from the sign-up function
- **AND** response Content-Type is application/json
- **NOTE**: Unlike login endpoint, sign-up has no restrictions on response format - any valid JSON is accepted

#### Scenario: Sign-up function not deployed

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function does not exist in database
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message indicating sign-up function not found

#### Scenario: Sign-up function execution error

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function execution fails (non-zero exit, invalid output)
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message

#### Scenario: Invalid JSON output from sign-up function

- **WHEN** POST request is made to `/api/auth/sign-up`
- **AND** "sign-up" function executes but returns invalid JSON
- **THEN** response status is 500 Internal Server Error
- **AND** response body contains JSON error message indicating invalid output format

### Requirement: Reserved Sign-Up Function Name

The application SHALL reserve the function name "sign-up" for registration purposes.

#### Scenario: Block direct sign-up function execution

- **WHEN** POST request is made to `/api/funk/sign-up`
- **THEN** response status is 404 Not Found
- **AND** response body contains JSON error message
- **AND** sign-up function is not executed

#### Scenario: Sign-up function accessible only via auth endpoint

- **WHEN** sign-up function is deployed
- **THEN** function can only be executed via `POST /api/auth/sign-up`
- **AND** function cannot be executed via `POST /api/funk/sign-up`

### Requirement: Sign-Up Function Deployment Restrictions

The application SHALL enforce restrictions on how the "sign-up" function can be deployed.

#### Scenario: Block sign-up function as process

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "sign-up"
- **AND** environment variables include `PROCESS=true`
- **THEN** response status is 400 Bad Request
- **AND** response body contains JSON error message indicating sign-up function cannot be a process
- **AND** function is not deployed

#### Scenario: Allow sign-up function deployment

- **WHEN** POST request is made to `/api/deploy`
- **AND** function name is "sign-up"
- **AND** environment variables do not include `PROCESS=true`
- **THEN** deployment proceeds normally
- **AND** function is stored in database

