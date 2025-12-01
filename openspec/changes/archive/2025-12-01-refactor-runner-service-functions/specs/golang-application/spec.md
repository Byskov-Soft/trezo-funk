## MODIFIED Requirements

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

#### Scenario: Runner code organization

- **WHEN** runner service code is examined
- **THEN** runner functions are organized with single responsibilities
- **AND** file path generation logic is extracted into dedicated helper functions
- **AND** JSON file creation and cleanup operations are in separate functions
- **AND** binary caching logic is organized into focused helper functions
- **AND** process execution logic is split into command setup, execution, and output handling functions
- **AND** individual functions are focused and ideally less than 50 lines each
- **AND** no function exceeds 100 lines
- **AND** all existing behavior and test coverage is maintained

