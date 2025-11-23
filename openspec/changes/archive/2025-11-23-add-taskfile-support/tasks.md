# Implementation Tasks

## 1. Create Taskfile.yml

- [x] 1.1 Create Taskfile.yml with version 3 schema
- [x] 1.2 Add `build` task to compile Go server binary
- [x] 1.3 Add `run` task to build and run server locally (using go run)
- [x] 1.4 Add `up` task to start full docker-compose stack
- [x] 1.5 Add `down` task to stop docker-compose stack
- [x] 1.6 Add `pg:up` task to start only PostgreSQL service
- [x] 1.7 Add `pg:down` task to stop PostgreSQL service
- [x] 1.8 Add `default` task that shows available tasks or runs a common task

## 2. Documentation

- [x] 2.1 Update README.md to mention Taskfile.yml and Task installation
- [x] 2.2 Add examples of using Task commands in README.md

## 3. Validation

- [x] 3.1 Test all Task commands work correctly
- [x] 3.2 Verify docker-compose commands target correct services
- [x] 3.3 Confirm build output matches expected binary location
