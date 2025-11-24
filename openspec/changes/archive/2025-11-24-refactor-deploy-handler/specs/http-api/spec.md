# http-api Specification Changes

## MODIFIED Requirements

### Requirement: Deploy Endpoint

The application SHALL provide a POST endpoint at `/api/deploy` for uploading function binaries and environment variables to the database.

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

#### Scenario: Error Handling Through Service Layer

- **WHEN** deployment error occurs during processing
- **THEN** service returns structured error information to handler
- **AND** handler maps service errors to appropriate HTTP status codes
- **AND** error response format remains identical to existing behavior
- **AND** all validation errors, database errors, and parsing errors are handled consistently

#### Scenario: Response Formatting

- **WHEN** deployment completes successfully
- **THEN** service returns deployment result with function metadata
- **AND** handler formats response using same JSON structure as before
- **AND** status code is 201 Created for new functions, 200 OK for updates
- **AND** response Content-Type remains application/json

#### Scenario: Backward Compatibility

- **WHEN** existing client makes POST request to `/api/deploy`
- **THEN** all request formats continue to work identically
- **AND** all response formats remain unchanged
- **AND** all validation rules and error messages are preserved
- **AND** no breaking changes to external API contract
