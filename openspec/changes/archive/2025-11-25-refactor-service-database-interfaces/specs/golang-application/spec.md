## MODIFIED Requirements

### Requirement: Deployment Service Component

The application SHALL provide a deployment service component that encapsulates deployment business logic, separating it from HTTP request handling concerns.

#### Scenario: Service Structure

- **WHEN** deployment service code is examined
- **THEN** `internal/server/service/deployer/deployer.go` file exists
- **AND** service provides a `DeploymentService` struct
- **AND** service accepts database interface (`FunctionUpserter`) in constructor
- **AND** service provides a `Deploy` method for handling deployments

#### Scenario: Service-Based Form Processing

- **WHEN** deployment service processes a deployment request
- **THEN** service parses multipart form data
- **AND** service extracts name, description, binary file, and environment variables
- **AND** service validates all required fields and data formats
- **AND** service returns structured request data or validation errors

#### Scenario: Service-Based Validation

- **WHEN** deployment service validates deployment request
- **THEN** service uses go-playground/validator for struct validation
- **AND** service validates file presence and non-empty binary data
- **THEN** service validates environment variable JSON format
- **AND** service returns structured validation errors when validation fails

#### Scenario: Service-Based Database Operations

- **WHEN** deployment service performs database operations
- **THEN** service calls database upsert function with deployment data
- **THEN** service handles database errors and transaction rollbacks
- **AND** service returns structured result with function metadata
- **AND** service indicates whether deployment was insert or update

#### Scenario: Service Error Handling

- **WHEN** deployment service encounters errors
- **THEN** service returns structured error types for different error categories
- **AND** parsing errors are distinguished from validation errors
- **AND** database errors are distinguished from business logic errors
- **AND** service provides error details suitable for HTTP response mapping

#### Scenario: Service Testability

- **WHEN** deployment service is tested
- **THEN** service can be tested independently of HTTP concerns
- **AND** service accepts `FunctionUpserter` database interface for mocking
- **AND** all business logic can be tested through unit tests with mock implementations
- **AND** service methods have clear inputs and outputs for testing
- **AND** unit tests can use mock database interfaces without real database connections

### Requirement: Function Runner Component

The application SHALL provide a function runner component that encapsulates function execution logic, separating it from HTTP request handling concerns.

#### Scenario: Runner component structure

- **WHEN** function execution code is examined
- **THEN** a dedicated runner component exists in `internal/server/service/runner/`
- **AND** runner component provides a method to execute functions by name
- **AND** runner handles binary caching, environment variable setup, and process execution
- **AND** runner validates function output as JSON
- **AND** runner accepts database interface (`FunctionRepository`) in constructor

#### Scenario: Runner handles binary caching

- **WHEN** runner executes a function
- **THEN** runner checks if binary file exists in cache
- **AND** if binary doesn't exist, runner retrieves it from database
- **AND** runner writes binary to filesystem cache if needed
- **AND** runner uses cached binary when available

#### Scenario: Runner handles environment variables

- **WHEN** runner executes a function
- **THEN** runner retrieves environment variables from database
- **AND** runner builds environment variable slice for process execution
- **AND** runner sets environment variables in execution context

#### Scenario: Runner validates JSON output

- **WHEN** function execution completes successfully
- **THEN** runner captures STDOUT output from binary
- **AND** runner attempts to parse output as JSON
- **AND** if parsing fails, runner returns an error indicating invalid output format
- **AND** if parsing succeeds, runner returns the parsed JSON data

#### Scenario: Runner error handling

- **WHEN** function execution fails or produces invalid output
- **THEN** runner returns structured errors
- **AND** errors can be mapped to appropriate HTTP status codes by handlers
- **AND** error details are preserved for logging and debugging

#### Scenario: Runner testability

- **WHEN** function runner is tested
- **THEN** runner can be tested independently of HTTP concerns
- **AND** runner accepts `FunctionRepository` database interface for mocking
- **AND** all business logic can be tested through unit tests with mock implementations
- **AND** runner methods have clear inputs and outputs for testing
- **AND** unit tests can use mock database interfaces without real database connections


