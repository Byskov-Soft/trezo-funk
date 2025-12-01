## MODIFIED Requirements

### Requirement: Deploy Endpoint

The application SHALL provide a POST endpoint at `/api/deploy` for uploading function binaries and environment variables to the database.

#### Scenario: Authentication required

- **WHEN** POST request is made to `/api/deploy`
- **AND** authentication is enabled
- **THEN** request must include valid `Authorization: Bearer <key>` header
- **AND** request fails with 401 Unauthorized if authentication fails

#### Scenario: Handler-Service Separation

- **WHEN** POST request is made to `/api/deploy`
- **THEN** HTTP handler focuses only on request/response concerns
- **AND** deployment business logic is delegated to a dedicated deployment service
- **AND** handler receives structured result from service and formats HTTP response
- **AND** all existing behavior and response formats are preserved

#### Scenario: Service-Based Request Processing

- **WHEN** POST request is made to `/api/deploy` with multipart form data
- **THEN** handler delegates form parsing to deployment service
- **AND** service extracts name, description, binary file, and environment variables
- **AND** service validates request using same validation rules as before
- **AND** service performs database upsert operation with transactional consistency
- **AND** service returns structured result to handler for HTTP response formatting

#### Scenario: Long-running process detection

- **WHEN** POST request is made to `/api/deploy` with environment variables
- **AND** environment variables include `PROCESS=true`
- **THEN** deployment service detects this as a long-running process deployment
- **AND** service stores all environment variables in database (including `PROCESS=true`)
- **AND** service performs full binary validation (filesystem checks) before starting process
- **AND** if function already exists with a running process, existing process is stopped first
- **AND** new process is started immediately after successful deployment
- **AND** process PID is stored in database

#### Scenario: Process start on deployment

- **WHEN** POST request is made to `/api/deploy` with `PROCESS=true` environment variable
- **AND** deployment succeeds
- **THEN** long-running process is started immediately after database upsert
- **AND** binary is validated using full filesystem checks (not just in-memory validation)
- **AND** process PID is captured and stored in database
- **AND** if process start fails, deployment returns error response

#### Scenario: Process stop on re-deployment

- **WHEN** POST request is made to `/api/deploy` with `PROCESS=true` environment variable
- **AND** function with same name already exists
- **AND** existing function has a non-null PID in database
- **THEN** existing process is stopped (SIGTERM, then SIGKILL if needed) before deploying new version
- **AND** PID is cleared from database
- **AND** new process is started after successful deployment
- **AND** new PID is stored in database

#### Scenario: Error Handling Through Service Layer

- **WHEN** deployment error occurs during processing
- **THEN** service returns structured error information to handler
- **AND** handler maps service errors to appropriate HTTP status codes
- **AND** error response format remains identical to existing behavior
- **AND** all validation errors, database errors, and parsing errors are handled consistently
- **AND** process start errors are returned as deployment errors

#### Scenario: Response Formatting

- **WHEN** deployment completes successfully
- **THEN** service returns deployment result with function metadata
- **AND** handler formats response using same JSON structure as before
- **AND** status code is 201 Created for new functions, 200 OK for updates
- **AND** response Content-Type remains application/json

#### Scenario: Backward Compatibility

- **WHEN** existing client makes POST request to `/api/deploy` without `PROCESS=true`
- **THEN** all request formats continue to work identically
- **AND** all response formats remain unchanged
- **AND** all validation rules and error messages are preserved
- **AND** no process is started (only functions with `PROCESS=true` start processes)
- **AND** no breaking changes to external API contract (except authentication requirement)

