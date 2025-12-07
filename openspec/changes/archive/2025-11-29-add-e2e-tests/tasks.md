## 1. Implementation

- [x] 1.1 Create `bin/test-e2e.sh` script that:

  - Starts all services from `docker-compose-test.yml` (database, builder, server)
  - Waits for database healthcheck
  - Waits for server to be ready (health endpoint check)
  - Sets environment variables for tests (FUNK_DB_HOST, FUNK_DB_PORT, etc.)
  - Runs e2e tests with `go test`
  - Cleans up containers and volumes on exit (trap signals)

- [x] 1.2 Create e2e test directory structure:

  - Create `e2e-tests/` directory at project root
  - Add package declaration and test file structure

- [x] 1.3 Implement deploy e2e test:

  - Test makes real HTTP POST request to `http://localhost:8081/api/deploy`
  - Test creates multipart form with function name, description, binary file, and env vars
  - Test verifies 201 Created response for new function
  - Test verifies response JSON contains function metadata (id, name, description, timestamps)
  - Test verifies function is stored in database (query database directly)
  - Test verifies environment variables are stored correctly
  - Test verifies 200 OK response for function update (upsert behavior)

- [x] 1.4 Add test helper utilities:

  - Helper function to create multipart form requests
  - Helper function to wait for server readiness
  - Helper function to query database for verification

- [x] 1.5 Update Taskfile.yml (optional):
  - Add `test:e2e` task that runs `./bin/test-e2e.sh`

## 2. Validation

- [x] 2.1 Verify script starts all required services
- [x] 2.2 Verify script waits for services to be healthy
- [x] 2.3 Verify deploy e2e test passes against running server
- [x] 2.4 Verify cleanup removes containers and volumes
- [x] 2.5 Verify script handles errors gracefully
