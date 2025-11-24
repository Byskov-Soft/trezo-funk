## Context

The current `Funk` handler combines HTTP request handling, database queries, binary caching, file I/O, process execution, and response formatting in a single 155-line function. This violates separation of concerns and makes the code difficult to test and maintain. Additionally, the current implementation accepts any output from function binaries (returned as `text/plain`), which can lead to inconsistent API responses.

## Goals / Non-Goals

- Goals:

  - Separate HTTP concerns from execution concerns
  - Create a testable function runner component
  - Enforce JSON output validation for function binaries
  - Maintain backward compatibility for error handling
  - Keep existing binary caching and cleanup behavior

- Non-Goals:
  - Changing the database schema or query patterns
  - Modifying the binary execution mechanism (still uses `exec.Command`)
  - Changing the file-based payload delivery approach
  - Adding new features beyond refactoring and validation

## Decisions

- Decision: Extract function execution into a dedicated runner component

  - Rationale: Separates concerns, improves testability, and allows for future enhancements (timeout management, resource limits, etc.) without modifying the HTTP handler. The runner will encapsulate all execution-related logic including binary caching, environment setup, execution, and output validation.
  - Implementation: Create `internal/server/runner/runner.go` (or similar) with a `FunctionRunner` struct that takes database connection and provides a `Run` method. The handler will call the runner and handle HTTP-specific concerns.
  - Alternatives considered: Keeping everything in the handler (rejected - too complex), creating a separate package for execution (accepted - better organization)

- Decision: Validate function output as JSON

  - Rationale: Ensures consistent API responses and prevents malformed output from being returned to clients. JSON validation provides a clear contract for function behavior.
  - Implementation: After capturing STDOUT from binary execution, attempt to parse it as JSON. If parsing fails, return a 500 error indicating invalid output format. On success, return the JSON with `Content-Type: application/json`.
  - Alternatives considered: Accepting any output format (rejected - inconsistent API), validating but allowing other formats (rejected - adds complexity without clear benefit)

- Decision: Maintain existing error handling patterns

  - Rationale: No need to change error response format or handling logic during refactoring. Errors from the runner will be translated to appropriate HTTP responses by the handler.
  - Implementation: Runner returns structured errors that the handler can map to HTTP status codes. Existing error response format is preserved.

## Risks / Trade-offs

- Risk: JSON validation may break existing functions that output non-JSON

  - Mitigation: This is an intentional breaking change to enforce consistency. Functions should be updated to output JSON.

- Risk: Additional parsing overhead for every execution

  - Mitigation: JSON parsing is fast and necessary for validation. The overhead is minimal compared to process execution time.

- Trade-off: More files/components vs. simpler structure
  - Decision: Prefer separation of concerns for maintainability. The additional file is worth the improved organization.

## Migration Plan

1. Implement the function runner component with JSON validation
2. Refactor the handler to use the runner
3. Update tests to cover both handler and runner
4. Verify existing functions output JSON (or update them)
5. Deploy and monitor for any validation failures

## Open Questions

- Should we provide a migration path for functions that don't output JSON? (Answer: No - this is a breaking change that enforces the contract)
- Should validation be configurable? (Answer: No - JSON output is a requirement)
