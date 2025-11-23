## ADDED Requirements

### Requirement: Test Endpoint
The application SHALL provide a test endpoint for validating process execution and output capture.

#### Scenario: Test endpoint request
- **WHEN** GET request is made to /api/test
- **THEN** response status is 200 OK
- **AND** response body contains the output from executing the test script

#### Scenario: Test script file creation
- **WHEN** GET request is made to /api/test
- **AND** /tmp/trezo-funk-test.sh does not exist
- **THEN** file /tmp/trezo-funk-test.sh is created
- **AND** file contains the content: `echo "Hello trezo-funk-test"`

#### Scenario: Test script execution
- **WHEN** GET request is made to /api/test
- **THEN** /tmp/trezo-funk-test.sh is executed using Go's process execution mechanism
- **AND** STDOUT output from the script is captured
- **AND** captured output is returned in the response body

#### Scenario: Existing script file
- **WHEN** GET request is made to /api/test
- **AND** /tmp/trezo-funk-test.sh already exists
- **THEN** existing file is used (not overwritten)
- **AND** script is executed and output is returned

#### Scenario: Execution error handling
- **WHEN** script execution fails
- **THEN** response status is 500 Internal Server Error
- **AND** response contains error information

