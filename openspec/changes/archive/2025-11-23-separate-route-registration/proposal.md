# Change: Separate Route Registration

## Why

Currently, route registration is handled directly in `internal/server/server.go` via the `registerRoutes()` method. As the application grows and more routes are added, keeping route registration separate from server initialization will improve code organization, maintainability, and make it easier to locate and manage routes.

## What Changes

- Create `internal/server/router.go` to handle route registration
- Move route registration logic from `server.go` to `router.go`
- Keep `handleHealth` handler method in `server.go` (as it's closely tied to server state)
- Update `server.go` to call the new route registration function

## Design Approach

The `Server` struct remains in `server.go` (it's the primary type for the package). The `router.go` file will contain a `RegisterRoutes` function that takes both the router (`*chi.Mux`) and the server instance (`*Server`) as parameters. This allows the route registration function to:

- Register routes that call methods on the `Server` instance (e.g., `s.handleHealth`)
- Access server dependencies when needed for route registration
- Keep the `Server` struct and its methods in `server.go` while organizing route setup separately

This follows the common Go pattern where types stay in their primary file, and helper functions that operate on those types can be organized in separate files within the same package.

## Impact

- Affected specs: `golang-application` (Project Structure requirement)
- Affected code:
  - `internal/server/server.go` (refactor `registerRoutes` call)
  - `internal/server/router.go` (new file for route registration)
