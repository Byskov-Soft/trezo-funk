# Design: Integration Test Support for Database Layer

## Overview

Integration tests for the database layer should run against a real PostgreSQL instance provisioned by `docker-compose-test.yml`. The workflow must be general enough to support future integration tests for other modules.

## Workflow

1. Taskfile command triggers integration test runner.
2. Runner (shell script in `/bin/`) starts `docker-compose-test.yml` services.
3. Wait for database healthcheck to pass.
4. Run Go integration tests (e.g., with build tag or directory convention).
5. Teardown test environment (stop/remove containers).

## Extensibility

- The runner should allow adding new integration tests without changes to orchestration logic.
- Documentation should guide contributors on adding new integration tests.

## Trade-offs

- Using a shell script for orchestration is simple and transparent, but may require maintenance as test complexity grows.
- Build tags vs. directory structure for Go integration tests: build tags are flexible, directory structure is explicit.

## Open Questions

- Should integration tests be separated from unit tests in Go (build tags or directory)?
- Should teardown always run, or be optional for debugging?

---

See proposal.md and tasks.md for context and implementation steps.
