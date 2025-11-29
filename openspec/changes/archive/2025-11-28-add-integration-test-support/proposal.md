# Change: Add Integration Test Support

## Why

Enable robust integration testing for database code against a real PostgreSQL instance while providing a general workflow for future integration tests.

## What Changes

- Add Taskfile command to run integration tests using `docker-compose-test.yml`
- Create orchestration script in `/bin/` for test environment setup/teardown
- Document integration test workflow for contributors
- Initial focus on `internal/database/database.go` with extensible design

## Impact

- Affected specs: `testing/spec.md`
- Affected code: Taskfile.yml, `/bin/` directory, `internal/database/` tests
