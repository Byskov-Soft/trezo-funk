## ADDED Requirements

### Requirement: API Handler Utilities Organization

The application SHALL organize common API handler patterns into shared utilities within the `internal/server/api/` package to reduce duplication and improve consistency.

#### Scenario: Response utilities organization

- **WHEN** API handler code is examined
- **THEN** `internal/server/api/response.go` file exists
- **AND** file provides `RespondJSON(w, statusCode, data)` function for standardized JSON responses
- **AND** function sets Content-Type header to application/json
- **AND** function sets HTTP status code
- **AND** function encodes data as JSON
- **AND** all handlers use this utility instead of manual JSON encoding

#### Scenario: Error handling utilities organization

- **WHEN** API handler code is examined
- **THEN** `internal/server/api/errors.go` file exists
- **AND** file provides error handling functions that map service errors to HTTP responses
- **AND** `HandleDeploymentError(w, err)` maps deployer.DeploymentError to appropriate HTTP status codes
- **AND** `HandleDeletionError(w, err)` maps deleter.DeletionError to appropriate HTTP status codes
- **AND** `HandleProcessManagementError(w, err)` maps processmanager.ProcessManagementError to appropriate HTTP status codes
- **AND** all error handlers use `utils.RespondError` for consistent error response format
- **AND** error handlers log appropriate errors before responding
- **AND** no duplicate error handling functions exist in individual handler files

#### Scenario: Handler refactoring

- **WHEN** API handlers are examined
- **THEN** handlers use shared response utilities from `response.go` instead of manual JSON encoding
- **AND** handlers use shared error handlers from `errors.go` instead of local error handling functions
- **AND** all existing API behavior and response formats are preserved
- **AND** error response formats remain consistent across all endpoints

#### Scenario: Utility testability

- **WHEN** API handler utilities are tested
- **THEN** response utilities have unit tests verifying correct header and status code setting
- **AND** error handling utilities have unit tests verifying correct error-to-status-code mapping
- **AND** utilities can be tested independently of HTTP handlers
- **AND** all existing handler tests continue to pass after refactoring
