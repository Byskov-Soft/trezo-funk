# Change: Add BounceManager Service

## Why

The application needs a mechanism to determine if function execution requests should be rejected due to server state (e.g., server busy, maintenance mode, load conditions). Currently, all function execution requests proceed immediately without any server-side state checks. A BounceManager service will provide a centralized way to evaluate whether requests should be bounced before execution, and to track execution metrics after completion for future bounce decisions.

## What Changes

- Add new `BounceManager` service in `internal/server/service/bouncemanager/`
- `BounceManager` provides `Bounce(envVars map[string]string) (bool, string)` method that returns whether to bounce and a bounce message
- `BounceManager` provides `Update(envVars map[string]string)` method to adjust counts/metrics after function execution
- For initial implementation, `Bounce()` method returns `false` (no bouncing) as bounce scenarios are still being determined
- Integrate bounce check before function execution in:
  - `internal/server/api/funk.go` (default functions)
  - `internal/server/api/auth.go` (login and sign-up functions)
  - `internal/server/api/upload.go` (upload handler functions)
- Integrate update call after function execution in the same three API files
- When bounce is true, return appropriate HTTP error response (e.g., 503 Service Unavailable) with bounce message
- BounceManager receives all environment variables passed to the function (including metadata like META*TYPE). BounceManager ignores any SRV_* prefixed variables (which are server-provided and automatically injected) if they are present

## Impact

- Affected specs: `http-api` (function execution endpoints), `golang-application` (new service component)
- Affected code:
  - `internal/server/service/bouncemanager/` - new service directory with singleton pattern (createBounceManager, getBounceManager)
  - `internal/server/api/funk.go` - bounce check/update before/after execution using getBounceManager()
  - `internal/server/api/auth.go` - bounce check/update before/after execution using getBounceManager()
  - `internal/server/api/upload.go` - bounce check/update before/after execution using getBounceManager()
  - `internal/server/server.go` - initialize BounceManager singleton using createBounceManager()
