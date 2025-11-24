# Change: Refactor Server Directory Structure

## Why

The current server directory structure mixes HTTP handlers with business logic services at the same level, making the codebase organization less clear. The `handlers` directory name doesn't clearly indicate it contains HTTP API handlers, and the `deployer` and `runner` services are at the same level as handlers, obscuring their role as business logic services. This refactoring improves code organization by:

- Renaming `handlers` to `api` to clearly indicate HTTP API layer
- Grouping business logic services (`deployer` and `runner`) under a dedicated `service` directory
- Following common Go project conventions for layered architecture
- Making the separation between HTTP layer and business logic more explicit

## What Changes

- **Rename** `internal/server/handlers/` to `internal/server/api/`
- **Create** new `internal/server/service/` directory
- **Move** `internal/server/deployer/` to `internal/server/service/deployer/`
- **Move** `internal/server/runner/` to `internal/server/service/runner/`
- **Update** all import paths to reflect new directory structure:
  - `router.go` imports from `api` instead of `handlers`
  - `api/deploy.go` imports from `service/deployer` instead of `deployer`
  - `api/funk.go` imports from `service/runner` instead of `runner`
- Package names remain unchanged (`package api`, `package deployer`, `package runner`)

## Impact

- Affected specs: `golang-application` (modified directory structure requirements)
- Affected code:
  - `internal/server/router.go` (import path update)
  - `internal/server/handlers/` → `internal/server/api/` (directory rename, all files)
  - `internal/server/deployer/` → `internal/server/service/deployer/` (directory move)
  - `internal/server/runner/` → `internal/server/service/runner/` (directory move)
- No changes to external API behavior or functionality
- Improved code organization and maintainability
- Clearer separation of concerns between HTTP layer and business logic
