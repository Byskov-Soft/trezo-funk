## 1. Update Delete Endpoint Tests

- [x] 1.1 Update `delete_test.go` to use `DELETE /api/resource/{name}/delete` instead of `DELETE /api/funk/{function-name}`
- [x] 1.2 Update test URL construction to use new endpoint path
- [x] 1.3 Verify tests still cover successful deletion, idempotent deletion, and multiple cached files scenarios
- [x] 1.4 Add test scenario for deleting running process (should stop process first)

## 2. Add Process Start Endpoint Tests

- [x] 2.1 Create `process_start_test.go` with e2e tests for `POST /api/process/{function-name}/start`
- [x] 2.2 Test successful process start (function exists, is a process, not running)
- [x] 2.3 Test process already running (should return 409 Conflict)
- [x] 2.4 Test function not found (should return 404 Not Found)
- [x] 2.5 Test non-process function (should return 400 Bad Request)
- [x] 2.6 Test authentication requirement (should return 401 Unauthorized without API key)

## 3. Add Process Stop Endpoint Tests

- [x] 3.1 Create `process_stop_test.go` with e2e tests for `POST /api/process/{function-name}/stop`
- [x] 3.2 Test successful process stop (function exists, process running)
- [x] 3.3 Test process not running (should return 200 OK, idempotent)
- [x] 3.4 Test function not found (should return 404 Not Found)
- [x] 3.5 Test authentication requirement (should return 401 Unauthorized without API key)

## 4. Add Process Disable Endpoint Tests

- [x] 4.1 Create `process_disable_test.go` with e2e tests for `POST /api/process/{function-name}/disable`
- [x] 4.2 Test successful process disable (function exists, is a process)
- [x] 4.3 Test function not found (should return 404 Not Found)
- [x] 4.4 Test non-process function (should return 400 Bad Request)
- [x] 4.5 Test authentication requirement (should return 401 Unauthorized without API key)
- [x] 4.6 Verify disabled process continues running but won't be restarted by scheduler

## 5. Add Process Enable Endpoint Tests

- [x] 5.1 Create `process_enable_test.go` with e2e tests for `POST /api/process/{function-name}/enable`
- [x] 5.2 Test successful process enable (function exists, is a process)
- [x] 5.3 Test function not found (should return 404 Not Found)
- [x] 5.4 Test non-process function (should return 400 Bad Request)
- [x] 5.5 Test authentication requirement (should return 401 Unauthorized without API key)
- [x] 5.6 Verify enabled process will be monitored by scheduler

## 6. Add Status Endpoint Tests

- [x] 6.1 Create `status_test.go` with e2e tests for `GET /api/status`
- [x] 6.2 Test successful status retrieval with empty deployment (should return empty array)
- [x] 6.3 Test status retrieval with regular functions (should show `is_process: false`, `process_status: null`)
- [x] 6.4 Test status retrieval with long-running processes (should show `is_process: true`, detailed `process_status`)
- [x] 6.5 Test mixed functions and processes (should show both types correctly)
- [x] 6.6 Test authentication requirement (should return 401 Unauthorized without API key)
- [x] 6.7 Verify process_status includes `enabled`, `restart_count`, and `running` fields

## 7. Validation

- [x] 7.1 Run `./bin/test-e2e.sh` to verify all tests pass
- [x] 7.2 Verify test coverage for all new endpoints
- [x] 7.3 Ensure tests follow existing e2e test patterns and conventions

