## Context

The BounceManager service is designed to provide a centralized mechanism for determining whether function execution requests should be rejected based on server state. This is not limited to error/load situations—it could also be used for maintenance mode scenarios where all requests should be bounced with a single configuration change.

## Goals / Non-Goals

- Goals:
  - Provide a single point of control for bounce decisions
  - Support future bounce scenarios (load, maintenance, etc.) without changing API handlers
  - Track execution metrics for future bounce logic
  - Receive all function environment variables to make informed decisions
- Non-Goals:
  - Implement specific bounce scenarios in this change (returns false for now)
  - Add database persistence for bounce state (in-memory only for now)
  - Add configuration for bounce thresholds (hardcoded to false for now)

## Decisions

- Decision: BounceManager receives all environment variables (not just metadata), and ignores SRV_ variables if present

  - Rationale: Future bounce logic may need to consider any environment variable (e.g., function-specific rate limits, resource requirements). SRV_ variables are server-provided and automatically injected, so they are not relevant for bounce decisions. By having BounceManager ignore SRV_ variables rather than filtering them before passing, we simplify the code and avoid unnecessary filtering logic.
  - Alternative considered: Filter out SRV_ variables before passing to BounceManager, but this adds unnecessary complexity. It's simpler to pass all variables and let BounceManager ignore SRV_ variables internally.
  - Alternative considered: Only pass metadata variables (META\_\*), but this limits future flexibility

- Decision: Bounce check happens before function metadata retrieval in API handlers

  - Rationale: If we're bouncing everything (e.g., maintenance mode), we can avoid unnecessary database queries
  - Alternative considered: Check after metadata retrieval, but this adds unnecessary overhead for maintenance scenarios

- Decision: Update() is called after execution regardless of success/failure

  - Rationale: We want to track all execution attempts for future bounce logic
  - Alternative considered: Only update on success, but this would miss failed attempts that still consume resources

- Decision: BounceManager is a service (not middleware)
  - Rationale: Bounce logic needs access to function-specific metadata (env vars), which is not available at middleware level
  - Alternative considered: Middleware approach, but this would require passing function metadata through context, which is more complex

- Decision: BounceManager uses singleton pattern (package-level manager)
  - Rationale: BounceManager is stateless (for now) and used across multiple handlers. Singleton pattern avoids passing it through function parameters, simplifying handler signatures.
  - Implementation: Package provides `createBounceManager()` to initialize singleton in server.go, and `getBounceManager()` for handlers to access it.
  - Alternative considered: Passing BounceManager as parameter to handlers, but this requires updating all handler signatures and router wiring

## Risks / Trade-offs

- Risk: BounceManager adds overhead to every function execution

  - Mitigation: Initial implementation is trivial (returns false), so overhead is minimal. Future implementations can optimize as needed.

- Risk: BounceManager state is in-memory only (not persisted)

  - Mitigation: For initial implementation, this is acceptable. Future changes can add persistence if needed.

- Trade-off: Bounce check happens before metadata retrieval
  - Benefit: Can bounce all requests without DB overhead in maintenance mode
  - Cost: If bounce logic needs metadata, we still need to fetch it. This is acceptable as most bounce scenarios won't need metadata.

## Migration Plan

- No migration needed - this is a new feature that doesn't change existing behavior
- BounceManager returns false initially, so all existing behavior is preserved

## Open Questions

- What specific bounce scenarios will be implemented? (Deferred to future changes)
- Should bounce state be persisted? (Deferred to future changes)
- What metrics should Update() track? (Deferred to future changes)
- Should bounce messages be configurable? (Deferred to future changes)
