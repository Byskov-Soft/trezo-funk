## 1. Implementation

- [ ] 1.1 Create protocol utility function

  - Create function in `internal/utils/http.go` that returns protocol
  - Function should return "http" (hardcoded for now)
  - Function name: `GetProtocol()` returning string
  - This will be updated later when HTTPS support is added

- [ ] 1.2 Inject PROTOCOL in function execution

  - Update `internal/server/service/runner/runner.go`
  - In `executeFunction()` method, after injecting `INTERNAL_KEY`, also inject `PROTOCOL`
  - Use `utils.GetProtocol()` to get the protocol value
  - Add `PROTOCOL` to environment variables map before execution

- [ ] 1.3 Inject PROTOCOL in long-running process execution

  - Update `internal/server/service/processrunner/processrunner.go`
  - In `StartProcess()` method, after injecting `INTERNAL_KEY`, also inject `PROTOCOL`
  - Use `utils.GetProtocol()` to get the protocol value
  - Add `PROTOCOL` to environment variables map before process starts

## 2. Testing

- [ ] 2.1 Unit tests for protocol utility function

  - Test that `GetProtocol()` returns "http"
  - Test function exists and is callable

- [ ] 2.2 Integration tests for PROTOCOL injection

  - Test that PROTOCOL is present in function execution environment
  - Test that PROTOCOL is present in process execution environment
  - Test that PROTOCOL value is "http"

- [ ] 2.3 E2E tests for PROTOCOL availability

  - Deploy a function that reads PROTOCOL from environment
  - Execute function and verify PROTOCOL is available
  - Verify PROTOCOL value is "http"

## 3. Documentation

- [ ] 3.1 Update environment variables documentation

  - Document that `PROTOCOL` is automatically available to all functions
  - Add note about using PROTOCOL to construct URLs for function-to-function calls
  - Note that PROTOCOL currently always returns "http" and will be updated when HTTPS is implemented
