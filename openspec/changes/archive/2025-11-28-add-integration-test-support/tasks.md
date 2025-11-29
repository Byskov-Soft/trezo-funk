# Tasks: Integration Test Support for Database Layer

## 1. Infrastructure Setup

- [x] 1.1 Add Taskfile command to run integration tests using `docker-compose-test.yml`
- [x] 1.2 Create shell script in `/bin/` to orchestrate integration test setup, execution, and teardown

## 2. Test Implementation

- [x] 2.1 Add integration tests for `internal/database/database.go` with build tags
- [x] 2.2 Ensure integration tests use real database via orchestration script
- [x] 2.3 Validate integration test runner works for future tests (extensible design)

## 3. Documentation

- [x] 3.1 Document integration test workflow in `docs/testing/db-unit-testing.md` or similar
- [x] 3.2 Include examples for adding new integration tests

## 4. Specification

- [x] 4.1 Update specs in `openspec/changes/add-integration-test-support/specs/testing/spec.md`
- [x] 4.2 Run `openspec validate add-integration-test-support --strict` and resolve all issues
