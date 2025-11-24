## 1. Directory Structure Changes

- [x] 1.1 Rename `internal/server/handlers/` directory to `internal/server/api/`
- [x] 1.2 Create new `internal/server/service/` directory
- [x] 1.3 Move `internal/server/deployer/` to `internal/server/service/deployer/`
- [x] 1.4 Move `internal/server/runner/` to `internal/server/service/runner/`

## 2. Import Path Updates

- [x] 2.1 Update import in `internal/server/router.go` from `handlers` to `api`
- [x] 2.2 Update import in `internal/server/api/deploy.go` from `deployer` to `service/deployer`
- [x] 2.3 Update import in `internal/server/api/funk.go` from `runner` to `service/runner`
- [x] 2.4 Verify all other files that import these packages are updated (if any)

## 3. Package Name Updates

- [x] 3.1 Update package declaration in all files under `api/` from `package handlers` to `package api`
- [x] 3.2 Verify package declarations in `service/deployer/` and `service/runner/` remain unchanged

## 4. Validation

- [x] 4.1 Run `go build` to verify all imports resolve correctly
- [x] 4.2 Run `go test ./...` to ensure all tests pass
- [x] 4.3 Verify application starts and routes are registered correctly
- [x] 4.4 Test all API endpoints to ensure no regressions
- [x] 4.5 Validate OpenSpec proposal with `openspec validate refactor-server-structure --strict`

