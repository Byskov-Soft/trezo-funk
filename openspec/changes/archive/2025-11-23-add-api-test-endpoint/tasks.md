## 1. Handler Organization

- [x] 1.1 Create `internal/server/handlers/` directory
- [x] 1.2 Create `internal/server/handlers/health.go` with `Health(s *server.Server) http.HandlerFunc` function
- [x] 1.3 Move health check logic from `server.go` to `handlers.Health` function
- [x] 1.4 Remove `handleHealth` method from `internal/server/server.go`
- [x] 1.5 Update `router.go` to import handlers package and register: `router.Get("/health", handlers.Health(s))`
- [x] 1.6 Verify health endpoint still works after the refactor

## 2. Test Endpoint Implementation

- [x] 2.1 Create `internal/server/handlers/test.go` file with `Test(s *server.Server) http.HandlerFunc` function
- [x] 2.2 Implement file creation logic: check if `/tmp/trezo-funk-test.sh` exists, create it with content `echo "Hello trezo-funk-test"` if missing
- [x] 2.3 Implement script execution using `os/exec` package to run the shell script
- [x] 2.4 Capture STDOUT output from the executed process
- [x] 2.5 Return the captured output as the HTTP response body
- [x] 2.6 Register the route `GET /api/test` in `internal/server/router.go` using `handlers.Test(s)`

## 3. Error Handling

- [x] 2.1 Handle file creation errors (permissions, disk space, etc.)
- [x] 2.2 Handle script execution errors (script not found, execution failure, etc.)
- [x] 2.3 Return appropriate HTTP status codes (200 for success, 500 for errors)
- [x] 2.4 Include error messages in response when failures occur

## 4. Validation

- [x] 4.1 Run `go build` to ensure code compiles
- [x] 4.2 Verify handler organization: `handlers/health.go` contains `Health` function, `handlers/test.go` contains `Test` function, `server.go` contains only lifecycle methods
- [x] 4.3 Verify router.go imports handlers package and registers routes correctly
- [x] 4.4 Test `/health` endpoint to ensure it still works after moving handler
- [x] 4.5 Test endpoint with `curl GET /api/test` and verify output is "Hello trezo-funk-test"
- [x] 4.6 Verify script file is created on first request
- [x] 4.7 Verify subsequent requests use existing file (no overwrite)
- [x] 4.8 Check that code follows Go formatting standards
