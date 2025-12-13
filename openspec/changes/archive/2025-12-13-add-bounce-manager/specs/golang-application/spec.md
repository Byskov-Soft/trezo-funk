## ADDED Requirements

### Requirement: BounceManager Service Component

The application SHALL provide a BounceManager service component that determines whether function execution requests should be rejected based on server state.

#### Scenario: BounceManager service structure

- **WHEN** BounceManager service code is examined
- **THEN** `internal/server/service/bouncemanager/` directory exists
- **AND** `bouncemanager.go` file exists in the directory
- **AND** service provides `BounceManager` struct
- **AND** service provides package-level singleton pattern with `createBounceManager()` and `getBounceManager()` functions
- **AND** `createBounceManager()` initializes the singleton instance
- **AND** `getBounceManager()` returns the singleton instance (or nil if not initialized)

#### Scenario: Bounce method signature

- **WHEN** BounceManager service is examined
- **THEN** service provides `Bounce(envVars map[string]string) (bool, string)` method
- **AND** method receives all environment variables that will be passed to the function (excluding SRV\_ prefixed variables which are server-provided)
- **AND** method returns boolean indicating whether to bounce the request
- **AND** method returns string containing bounce message (empty if no bounce)

#### Scenario: Update method signature

- **WHEN** BounceManager service is examined
- **THEN** service provides `Update(envVars map[string]string)` method
- **AND** method receives all environment variables that were passed to the function (excluding SRV\_ prefixed variables which are server-provided)
- **AND** method adjusts counts or metrics based on function execution
- **AND** method has no return value

#### Scenario: Initial bounce implementation

- **WHEN** BounceManager.Bounce() is called
- **THEN** method returns `false` (no bounce)
- **AND** method returns empty string for bounce message
- **AND** bounce logic is placeholder for future implementation

#### Scenario: Initial update implementation

- **WHEN** BounceManager.Update() is called
- **THEN** method executes without error
- **AND** method may track metrics for future bounce logic
- **AND** update logic is placeholder for future implementation

#### Scenario: BounceManager initialization

- **WHEN** server initializes
- **THEN** BounceManager singleton is created using `bouncemanager.createBounceManager()`
- **AND** singleton is initialized in `internal/server/server.go`
- **AND** singleton is accessible via `bouncemanager.getBounceManager()` from any package

#### Scenario: BounceManager integration in handlers

- **WHEN** API handlers are examined
- **THEN** Funk handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** Login handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** SignUp handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** Upload handler calls `bouncemanager.getBounceManager()` to access singleton
- **AND** handlers call BounceManager.Bounce() before function execution
- **AND** handlers call BounceManager.Update() after function execution
- **AND** handlers do not receive BounceManager as function parameter
