## 1. Implementation

- [x] 1.1 Create `internal/server/router.go` file
- [x] 1.2 Move route registration logic to `router.go` (create `RegisterRoutes(router *chi.Mux, s *Server)` function that registers routes using server methods)
- [x] 1.3 Update `server.go` to call the new `RegisterRoutes` function from `router.go`
- [x] 1.4 Verify `handleHealth` remains in `server.go`
- [x] 1.5 Test that health endpoint still works correctly

## 2. Validation

- [x] 2.1 Run `go build` to ensure code compiles
- [x] 2.2 Run `go test` if tests exist
- [x] 2.3 Verify `/health` endpoint responds correctly
- [x] 2.4 Check that code follows Go formatting standards
