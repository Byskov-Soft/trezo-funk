## 1. Update BuildCommandEnvironment Function

- [ ] 1.1 Update `internal/utils/env.go` to rename `JSON_OUT` to `SRV_JSON_OUT`
- [ ] 1.2 Add `SRV_PROTOCOL` parameter to `BuildCommandEnvironment` function signature (or pass config)
- [ ] 1.3 Add `SRV_PORT` parameter to `BuildCommandEnvironment` function signature (or pass config)
- [ ] 1.4 Inject `SRV_PROTOCOL` environment variable (default to "http")
- [ ] 1.5 Inject `SRV_PORT` environment variable (from config)
- [ ] 1.6 Update function signature to accept server config or individual values

## 2. Update Process Runner

- [ ] 2.1 Update `internal/server/service/processrunner/processrunner.go` to rename `INTERNAL_KEY` to `SRV_INTERNAL_KEY` in environment variables
- [ ] 2.2 Update `internal/server/service/processrunner/processrunner.go` to add `SRV_PROTOCOL` (default "http")
- [ ] 2.3 Update `internal/server/service/processrunner/processrunner.go` to add `SRV_PORT` (from config)
- [ ] 2.4 Ensure process runner receives server config or port value

## 3. Update Function Runner

- [ ] 3.1 Update `internal/server/service/runner/runner.go` to rename `INTERNAL_KEY` to `SRV_INTERNAL_KEY` in environment variables
- [ ] 3.2 Update `internal/server/service/runner/runner.go` to pass server config/port to `BuildCommandEnvironment`
- [ ] 3.3 Ensure runner has access to server configuration

## 4. Update Tests

- [ ] 4.1 Update `internal/utils/env_test.go` to test `SRV_JSON_OUT` instead of `JSON_OUT`
- [ ] 4.2 Add tests for `SRV_PROTOCOL` and `SRV_PORT` in `BuildCommandEnvironment`
- [ ] 4.3 Update process runner tests to verify `SRV_INTERNAL_KEY`, `SRV_PROTOCOL` and `SRV_PORT` are set
- [ ] 4.4 Update function runner tests to verify `SRV_INTERNAL_KEY` and new variables are set

## 5. Update E2E Tests and Test Functions

- [ ] 5.1 Update all test functions in `e2e-tests/testdata/` that reference `JSON_OUT` to use `SRV_JSON_OUT`
- [ ] 5.2 Update all test functions in `e2e-tests/testdata/` that reference `INTERNAL_KEY` to use `SRV_INTERNAL_KEY`
- [ ] 5.3 Update E2E tests that check for `JSON_OUT` or `INTERNAL_KEY` environment variables
- [ ] 5.4 Verify test functions can access `SRV_PROTOCOL` and `SRV_PORT`
- [ ] 5.5 Ensure test functions that make HTTP calls still use `INTERNAL_KEY` header (not `SRV_INTERNAL_KEY`)

## 6. Update Documentation

- [ ] 6.1 Update `docs/user/FUNCTION_DETAILS.md` to reference `SRV_JSON_OUT` instead of `JSON_OUT` and `SRV_INTERNAL_KEY` instead of `INTERNAL_KEY`
- [ ] 6.2 Update `docs/user/FUNCTION_DETAILS.md` to clarify that HTTP headers use `INTERNAL_KEY` (not `SRV_INTERNAL_KEY`)
- [ ] 6.3 Add section to `docs/user/FUNCTION_DETAILS.md` on URL construction using `SRV_PROTOCOL` and `SRV_PORT` for function-to-function calls (include Go and JavaScript examples)
- [ ] 6.4 Update `docs/user/PROCESS_DETAILS.md` to reference `SRV_INTERNAL_KEY` instead of `INTERNAL_KEY` and clarify HTTP header usage
- [ ] 6.5 Add section to `docs/user/PROCESS_DETAILS.md` on URL construction using `SRV_PROTOCOL` and `SRV_PORT` for function-to-function calls (include Go and JavaScript examples)
- [ ] 6.6 Update `docs/function-repo-structure.md` to reference `SRV_JSON_OUT` and `SRV_INTERNAL_KEY`
- [ ] 6.7 Update `docs/environment-variables.md` to document `SRV_*` variables
- [ ] 6.8 Document that `SRV_PROTOCOL` and `SRV_PORT` are available for function-to-function calls (host is always "localhost")
- [ ] 6.9 Document the distinction between `SRV_INTERNAL_KEY` (environment variable) and `INTERNAL_KEY` (HTTP header)
