# http-api Specification

## Purpose
TBD - created by archiving change add-golang-skeleton. Update Purpose after archive.
## Requirements
### Requirement: HTTP Server Setup
The application SHALL provide an HTTP server using Chi router.

#### Scenario: Server initialization
- **WHEN** application starts
- **THEN** Chi router instance is created
- **AND** middleware stack is configured (logger, recoverer, request ID)
- **AND** server listens on configured host and port

#### Scenario: Server configuration
- **WHEN** HTTP server is configured
- **THEN** read timeout is set to 15 seconds
- **AND** write timeout is set to 15 seconds
- **AND** idle timeout is set to 60 seconds

#### Scenario: Graceful shutdown
- **WHEN** shutdown signal is received (SIGINT, SIGTERM)
- **THEN** server stops accepting new connections
- **AND** existing connections are allowed to complete within 30 seconds
- **AND** server shuts down cleanly

### Requirement: Health Check Endpoint
The application SHALL provide a health check endpoint.

#### Scenario: Health check request
- **WHEN** GET request is made to /health
- **THEN** response status is 200 OK
- **AND** response body contains JSON with status and database connection state

#### Scenario: Healthy response
- **WHEN** application and database are healthy
- **THEN** response JSON contains "status": "healthy"
- **AND** response JSON contains "database": "connected"

#### Scenario: Unhealthy database
- **WHEN** database connection is unavailable
- **THEN** response status is 503 Service Unavailable
- **AND** response JSON contains "status": "unhealthy"
- **AND** response JSON contains "database": "disconnected"

### Requirement: HTTP Middleware
The application SHALL use Chi middleware for cross-cutting concerns.

#### Scenario: Request logging
- **WHEN** HTTP request is received
- **THEN** request method, path, and timestamp are logged
- **AND** response status and duration are logged after completion

#### Scenario: Panic recovery
- **WHEN** handler panics
- **THEN** panic is recovered by middleware
- **AND** 500 status is returned to client
- **AND** panic details are logged

#### Scenario: Request ID tracking
- **WHEN** HTTP request is received
- **THEN** unique request ID is generated or extracted from header
- **AND** request ID is included in all logs for that request
- **AND** request ID is returned in response header

### Requirement: HTTP Response Format
The application SHALL return consistent JSON responses.

#### Scenario: Success response
- **WHEN** request succeeds
- **THEN** response has appropriate 2xx status code
- **AND** response Content-Type is application/json
- **AND** response body is valid JSON

#### Scenario: Error response
- **WHEN** request fails
- **THEN** response has appropriate 4xx or 5xx status code
- **AND** response Content-Type is application/json
- **AND** response body contains error message in JSON format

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

