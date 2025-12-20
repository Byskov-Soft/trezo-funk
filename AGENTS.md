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
# Run component tests (requires Docker for database)
./bin/test.sh

# Run end-to-end tests (requires Docker for full stack)
./bin/test-e2e.sh
```

These scripts handle the complete test lifecycle:

- Starting test database and services via docker-compose-test.yml
- Waiting for services to be ready
- Running tests with proper environment configuration
- Cleaning up containers and volumes

**Important**: Tests use a hybrid approach - some components are real (like databases), others are mocked. Each test file has a comment at the top describing its mocking strategy.

See `docs/server-development/04-testing.md` for detailed testing documentation, including mocking strategies and best practices.

## Code Quality Guidelines

- When adding new files, assess if using interfaces will make code more testable.
- It is preferred to use a test file per implementation file instead of a big test file for multiple files.
