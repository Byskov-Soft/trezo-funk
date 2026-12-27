<!-- OPENSPEC:START -->

# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always open `@/openspec/AGENTS.md` when the request:

- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:

- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

Keep this managed block so 'openspec update' can refresh the instructions.

<!-- OPENSPEC:END -->

## Testing

This project uses shell scripts to orchestrate test environments. To run tests:

```bash
# Run unit tests
./bin/test-unit.sh

# Run integrations tests - uses docker-compose-test.yml (database only)
./bin/test-integration.sh

# Run API tests - uses docker-compose-test.yml
./bin/test-api.sh
```

Integration/API test lifecycle:

- Starting test database and/or services via docker-compose-test.yml
- Waiting for services to be ready
- Running tests with proper environment configuration
- Cleaning up containers and volumes

See `docs/server-development/04-testing.md` for detailed testing documentation, including mocking strategies and best practices.

## Platform Contract

`docs/function-development/` is the only documentation of the contract with deployed functions and processes. Other repositories refer to it instead of copying it.

- When you change the contract (endpoints, `META_*` or `SRV_*` variables, input and output, exit codes, process lifecycle), update these pages in the same change.
- Increase the contract version and add a row to its table, as described in `docs/function-development/README.md`.

## Code Quality Guidelines

- When adding new files, assess if using interfaces will make code more testable.
- It is preferred to use a test file per implementation file instead of a big test file for multiple files.
