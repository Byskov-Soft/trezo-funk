# Project Context

## Purpose
Trezo-funk is a serverless function execution framework that allows running functions (Go or JavaScript) stored in a PostgreSQL database. The framework provides a Go-based HTTP server that dynamically fetches function code from the database, executes it using the appropriate runtime (Go compiler or Node.js), and captures output through file-based I/O rather than STDOUT to avoid logging conflicts.

## Tech Stack
- **Language**: Go (server implementation)
- **Database**: PostgreSQL (function storage)
- **JavaScript Runtime**: Node.js (for JS function execution)
- **Go Compiler**: Native Go toolchain (for Go function compilation/execution)
- **HTTP Server**: Go net/http package
- **Database Driver**: lib/pq or pgx for PostgreSQL connectivity

## Project Conventions

### Code Style
- **Go**: Follow standard Go formatting (gofmt), use go vet for linting
- **Naming**: snake_case for Go variables/functions, PascalCase for exported symbols
- **Comments**: GoDoc comments for public APIs, inline comments for complex logic
- **Error Handling**: Idiomatic Go error handling with proper error wrapping
- **Database**: Use prepared statements, parameterized queries

### Architecture Patterns
- **HTTP Router**: URI-based function routing (e.g., /functions/{function_name})
- **Dynamic Execution**: Fetch function code from DB, write to temp file, execute
- **Dual Runtime Support**: Handle both Go (.go files) and JavaScript (.js files)
- **File-based I/O**: Functions write output to predetermined files instead of STDOUT
- **Stateless Design**: Each function execution is independent with clean isolation

### Testing Strategy
- **Unit tests**: Test individual components (database queries, file handling)
- **Integration tests**: Test full HTTP endpoints with real database
- **Function tests**: Test both Go and JavaScript function execution
- **Security tests**: Validate input sanitization and execution isolation
- **Test framework**: Go testing package with table-driven tests

### Git Workflow
- **Branching**: Feature branches from main, use descriptive names
- **Commits**: Atomic commits with clear messages, conventional commits format
- **Pull Requests**: Detailed descriptions, include test results
- **Tags**: Version releases with semantic versioning

## Domain Context
This is a serverless function execution framework focused on:
- Dynamic function loading from PostgreSQL database
- Support for both Go and JavaScript runtimes
- HTTP-based function invocation
- File-based output capture to avoid STDOUT conflicts
- Secure execution environment with proper isolation
- Database schema for storing function metadata and code

## Important Constraints
- **Security**: Must prevent code injection and ensure execution isolation
- **Performance**: Optimize for function cold starts and execution overhead
- **Database**: Functions stored as TEXT (JS) or BYTEA (Go binaries)
- **File I/O**: Output must go to predetermined files, not STDOUT
- **Error Handling**: Proper HTTP status codes and error responses
- **Resource Management**: Clean up temporary files after execution

## External Dependencies
- **PostgreSQL**: Database for storing function definitions and code
- **Node.js**: JavaScript runtime for executing JS functions
- **Go Toolchain**: Native Go compiler for executing Go functions
- **HTTP Libraries**: Go net/http for server implementation
- **Database Drivers**: lib/pq or pgx for PostgreSQL connectivity
