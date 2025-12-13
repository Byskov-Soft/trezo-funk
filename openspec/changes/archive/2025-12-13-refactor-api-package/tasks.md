## 1. Preparation

- [x] 1.1 Identify all files that import from `internal/server/api` package
- [x] 1.2 Document current package structure and dependencies

## 2. Create New Directory Structure

- [x] 2.1 Create `internal/server/api/common/` directory
- [x] 2.2 Create `internal/server/api/public/` directory
- [x] 2.3 Create `internal/server/api/user/` directory
- [x] 2.4 Create `internal/server/api/admin/` directory

## 3. Move Common Utilities

- [x] 3.1 Move `response.go` to `internal/server/api/common/` and update package declaration
- [x] 3.2 Move `response_test.go` to `internal/server/api/common/` and update package declaration
- [x] 3.3 Move `errors.go` to `internal/server/api/common/` and update package declaration
- [x] 3.4 Move `errors_test.go` to `internal/server/api/common/` and update package declaration
- [x] 3.5 Update imports in moved files to use `trezo-funk/internal/server/api/common`

## 4. Move Public Endpoints

- [x] 4.1 Move `health.go` to `internal/server/api/public/` and update package declaration
- [x] 4.2 Move `health_test.go` to `internal/server/api/public/` and update package declaration
- [x] 4.3 Update imports in moved files

## 5. Move User Endpoints

- [x] 5.1 Move `auth.go` to `internal/server/api/user/` and update package declaration
- [x] 5.2 Move `auth_test.go` to `internal/server/api/user/` and update package declaration
- [x] 5.3 Move `funk.go` to `internal/server/api/user/` and update package declaration
- [x] 5.4 Move `funk_test.go` to `internal/server/api/user/` and update package declaration
- [x] 5.5 Move `upload.go` to `internal/server/api/user/` and update package declaration
- [x] 5.6 Move `upload_test.go` to `internal/server/api/user/` and update package declaration
- [x] 5.7 Update imports in moved files to reference `common` package for shared utilities

## 6. Move Admin Endpoints

- [x] 6.1 Move `deploy.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.2 Move `deploy_test.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.3 Move `resource_delete.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.4 Move `resource_delete_test.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.5 Move `status.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.6 Move `status_test.go` to `internal/server/api/admin/` and update package declaration
- [x] 6.7 Move `process/` directory to `internal/server/api/admin/process/`
- [x] 6.8 Update package declarations in all process files
- [x] 6.9 Update imports in moved files to reference `common` package for shared utilities

## 7. Update Router and Dependencies

- [x] 7.1 Update `internal/server/router.go` with new import paths
- [x] 7.2 Update handler references in router to use new package paths
- [x] 7.3 Find and update any other files importing from `internal/server/api`
- [x] 7.4 Update e2e tests if they import from api package

## 8. Validation

- [x] 8.1 Run `go build` to verify compilation
- [x] 8.2 Run unit tests: `./bin/test-unit.sh`
- [x] 8.3 Run integration tests: `./bin/test-integration.sh`
- [x] 8.4 Run e2e tests: `./bin/test-e2e.sh`
- [x] 8.5 Verify all imports are correctly updated
- [x] 8.6 Verify no broken references remain
