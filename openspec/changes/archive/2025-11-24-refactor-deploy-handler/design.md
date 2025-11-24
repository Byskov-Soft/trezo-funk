## Context

The current `Deploy` handler combines HTTP request handling, multipart form parsing, validation, database operations, and response formatting in a single 203-line function. This violates separation of concerns and makes the code difficult to test and maintain. The handler has multiple helper functions but they're all tightly coupled to HTTP concerns, making unit testing of deployment logic challenging.

## Goals / Non-Goals

- Goals:

  - Separate HTTP concerns from deployment business logic
  - Create a testable deployment service component
  - Maintain backward compatibility for all API behavior
  - Keep existing validation rules and error handling
  - Preserve upsert behavior and response formats

- Non-Goals:

  - Changing the database schema or query patterns
  - Modifying validation rules or business logic
  - Changing the external API behavior or response formats
  - Adding new features beyond refactoring

## Decisions

- Decision: Extract deployment logic into a dedicated service component

  - Rationale: Separates concerns, improves testability, and allows for future enhancements (like deployment pipelines, validation hooks, etc.) without modifying the HTTP handler. The service will encapsulate all deployment-related logic including form parsing, validation, and database operations.
  - Implementation: Create `internal/server/deployer/deployer.go` with a `DeploymentService` struct that takes database connection and provides a `Deploy` method. The handler will call the service and handle HTTP-specific concerns.
  - Alternatives considered: Keeping everything in the handler (rejected - too complex), creating a separate package for deployment (accepted - better organization)

- Decision: Maintain existing validation and error handling patterns

  - Rationale: No need to change validation rules or error response format during refactoring. The service will return structured errors that the handler can map to appropriate HTTP responses.
  - Implementation: Service returns structured results/errors that the handler can translate to HTTP responses. Existing validation logic and error messages are preserved.

- Decision: Preserve all existing API behavior

  - Rationale: This is a pure refactoring change with no functional changes. All existing behavior including status codes, response formats, and validation rules must remain identical.
  - Implementation: The handler will continue to return the same responses with same status codes. The service will return domain objects that handler formats into HTTP responses, maintaining the same external API.

## Risks / Trade-offs

- Risk: Introduction of bugs during refactoring

  - Mitigation: Comprehensive testing of all scenarios including edge cases and error conditions. Maintain identical behavior for all inputs.

- Risk: Over-engineering the service component

  - Mitigation: Keep the service simple and focused on current requirements. Don't add unnecessary abstractions or interfaces.

- Trade-off: More files/components vs. simpler structure
  - Decision: Prefer separation of concerns for maintainability. The additional file is worth the improved organization and testability.

## Migration Plan

1. Implement the deployment service component with all existing logic
2. Refactor the handler to use the service component
3. Update tests to cover both handler and service components
4. Verify all existing behavior is preserved through comprehensive testing
5. Deploy and monitor for any behavioral differences

## Open Questions

- Should we extract validation logic into a separate component? (Answer: No - keep it in the service for now, can be extracted later if needed)
- Should the service handle response formatting or just return data? (Answer: Return structured data that handler formats, to maintain separation of concerns)
