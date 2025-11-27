# Unit Testing with Database Mocks

This document explains how database mocking works in the trezo-funk project and the different approaches available for testing database operations.

## SQL Pattern Testing

SQL pattern testing validates SQL queries directly through pgxmock. This approach:

1. **Sets up mock expectations** for specific SQL queries
2. **Executes the SQL patterns** directly through the mock interface
3. **Verifies behavior** through mock expectations and result validation

### Example Pattern

```go
func TestUpsertFunction_InsertNewFunction(t *testing.T) {
    // 1. Create mock pool
    mock, err := pgxmock.NewPool()
    if err != nil {
        t.Fatalf("Failed to create mock pool: %v", err)
    }
    defer mock.Close()

    // 2. Set up expectations for SQL operations
    mock.ExpectBegin()
    mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
        WithArgs("test-function").
        WillReturnError(pgx.ErrNoRows)
    mock.ExpectQuery(`INSERT INTO function \(name, description, "binary", created_at, updated_at\)
             VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\)
             RETURNING id, created_at, updated_at`).
        WithArgs(name, description, binary).
        WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
            AddRow(1, createdAt, updatedAt))
    mock.ExpectCommit()

    // 3. Execute SQL patterns directly through mock
    tx, err := mock.Begin(ctx)
    // ... execute actual SQL operations

    // 4. Verify expectations were met
    if err := mock.ExpectationsWereMet(); err != nil {
        t.Errorf("There were unfulfilled expectations: %v", err)
    }
}
```

## Key Concepts

### 1. Mock Expectations

Mock expectations define what SQL operations should be called and what they should return:

```go
// Expect a query with specific parameters
mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
    WithArgs("function-name").
    WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
        AddRow(1, time.Now()))

// Expect an execution (INSERT, UPDATE, DELETE)
mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
    WithArgs(1, "KEY", "value").
    WillReturnResult(pgxmock.NewResult("INSERT", 1))

// Expect transaction operations
mock.ExpectBegin()
mock.ExpectCommit()
mock.ExpectRollback()
```

### 2. SQL Pattern Matching

pgxmock uses regular expressions to match SQL patterns. Important considerations:

- **Escape special characters**: `\\$1` instead of `$1`
- **Handle quoted identifiers**: `"binary"` needs escaping in regex
- **Function calls**: `NOW()` needs escaping: `NOW\(\)`

```go
// Correct pattern matching
mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`)  // ✅ Works
mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = $1`)   // ❌ Fails
```

### 3. Error Simulation

Test error scenarios by making mocks return errors:

```go
// Simulate "not found" error
mock.ExpectQuery("SELECT id FROM function WHERE name = \\$1").
    WithArgs("non-existent").
    WillReturnError(pgx.ErrNoRows)

// Simulate database error
mock.ExpectExec("INSERT INTO function .*").
    WillReturnError(errors.New("connection failed"))
```

## Common Patterns

### Testing CRUD Operations

```go
// CREATE/UPDATE - Upsert pattern
func TestUpsertFunction(t *testing.T) {
    mock, _ := pgxmock.NewPool()
    defer mock.Close()

    // Transaction setup
    mock.ExpectBegin()

    // Check existence
    mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
        WithArgs(name).
        WillReturnError(pgx.ErrNoRows)  // or return existing row

    // Insert/Update operation
    mock.ExpectQuery(`INSERT INTO function .* RETURNING id, created_at, updated_at`).
        WithArgs(name, description, binary).
        WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
            AddRow(1, time.Now(), time.Now()))

    // Environment variables (if any)
    for key, value := range envVars {
        mock.ExpectExec("INSERT INTO environment .*").
            WithArgs(1, key, value).
            WillReturnResult(pgxmock.NewResult("INSERT", 1))
    }

    // Complete transaction
    mock.ExpectCommit()

    // Execute and verify
    // ... test implementation
}

// READ - Single row
func TestGetFunctionMetadata(t *testing.T) {
    mock, _ := pgxmock.NewPool()
    defer mock.Close()

    mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
        WithArgs("test-function").
        WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
            AddRow(1, time.Now()))

    // Execute and verify
    var metadata FunctionMetadata
    err := mock.QueryRow(ctx, "SELECT id, updated_at FROM function WHERE name = $1", "test-function").
        Scan(&metadata.ID, &metadata.UpdatedAt)

    // Assertions
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}

// READ - Multiple rows
func TestGetFunctionEnvVars(t *testing.T) {
    mock, _ := pgxmock.NewPool()
    defer mock.Close()

    rows := pgxmock.NewRows([]string{"key", "value"}).
        AddRow("KEY1", "value1").
        AddRow("KEY2", "value2")

    mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
        WithArgs(1).
        WillReturnRows(rows)

    // Execute and verify
    dbRows, err := mock.Query(ctx, "SELECT key, value FROM environment WHERE function_id = $1", 1)
    // ... process rows
}
```

### Testing Error Scenarios

```go
// Test "not found" scenarios
func TestGetFunctionMetadata_NotFound(t *testing.T) {
    mock, _ := pgxmock.NewPool()
    defer mock.Close()

    mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
        WithArgs("non-existent").
        WillReturnError(pgx.ErrNoRows)

    var metadata FunctionMetadata
    err := mock.QueryRow(ctx, "SELECT id, updated_at FROM function WHERE name = $1", "non-existent").
        Scan(&metadata.ID, &metadata.UpdatedAt)

    if err != pgx.ErrNoRows {
        t.Errorf("Expected pgx.ErrNoRows, got %v", err)
    }
}

// Test transaction rollback
func TestUpsertFunction_Rollback(t *testing.T) {
    mock, _ := pgxmock.NewPool()
    defer mock.Close()

    mock.ExpectBegin()
    mock.ExpectQuery("SELECT .*").WillReturnError(pgx.ErrNoRows)
    mock.ExpectQuery("INSERT .*").WillReturnError(errors.New("database error"))
    mock.ExpectRollback()  // Expect rollback, not commit

    // Execute operations that should fail
    // ... test implementation
}
```

## Best Practices

### 1. Use Descriptive Test Names

```go
// Good: Describes what and scenario
func TestUpsertFunction_InsertNewFunction(t *testing.T) { ... }
func TestGetFunctionMetadata_NonExistentFunction(t *testing.T) { ... }

// Avoid: Generic names
func TestUpsertFunction1(t *testing.T) { ... }
func TestGetFunction(t *testing.T) { ... }
```

### 2. Test Both Success and Failure Cases

```go
// Test successful operation
func TestGetFunctionBinary_ExistingFunction(t *testing.T) { ... }

// Test failure scenarios
func TestGetFunctionBinary_NonExistentFunction(t *testing.T) { ... }
func TestGetFunctionBinary_DatabaseError(t *testing.T) { ... }
```

### 3. Verify Mock Expectations

Always check that all expectations were met:

```go
if err := mock.ExpectationsWereMet(); err != nil {
    t.Errorf("There were unfulfilled expectations: %v", err)
}
```

### 4. Clean Up Resources

Always close mocks to prevent resource leaks:

```go
mock, err := pgxmock.NewPool()
if err != nil {
    t.Fatalf("Failed to create mock pool: %v", err)
}
defer mock.Close()  // Always clean up
```

### 5. Use Table-Driven Tests Where Appropriate

For tests with multiple similar scenarios:

```go
func TestGetFunctionMetadata_ErrorCases(t *testing.T) {
    tests := []struct {
        name     string
        mockSetup func(pgxmock.PgxPoolIface)
        expectedErr error
    }{
        {
            name: "non-existent function",
            mockSetup: func(mock pgxmock.PgxPoolIface) {
                mock.ExpectQuery("SELECT .*").WillReturnError(pgx.ErrNoRows)
            },
            expectedErr: pgx.ErrNoRows,
        },
        {
            name: "database error",
            mockSetup: func(mock pgxmock.PgxPoolIface) {
                mock.ExpectQuery("SELECT .*").WillReturnError(errors.New("db error"))
            },
            expectedErr: errors.New("db error"),
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mock, _ := pgxmock.NewPool()
            defer mock.Close()

            tt.mockSetup(mock)

            // Execute test
            // ... assertions
        })
    }
}
```

## Limitations

### 1. No Integration Testing

These are unit tests only. They don't test:

- Database connection logic
- Transaction isolation
- Performance characteristics
- Real database behavior

For comprehensive testing, complement these unit tests with integration tests that use a real database.

### 2. SQL Pattern Complexity

Complex SQL with dynamic components can be difficult to match with regex patterns. Keep SQL patterns simple and predictable in production code.

## DBPool Interface (Database Layer)

The `DB` struct now uses a `DBPool` interface instead of the concrete `*pgxpool.Pool` type. This enables unit testing of actual `DB` methods (like `UpsertFunction()`, `GetFunctionMetadata()`, etc.) with mocks.

### DBPool Interface

The `DBPool` interface is defined in `internal/database/database.go`:

```go
type DBPool interface {
    Begin(ctx context.Context) (pgx.Tx, error)
    QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
    Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
    Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)
    Ping(ctx context.Context) error
    Close()
}
```

The concrete `*pgxpool.Pool` automatically implements this interface (Go's implicit interface satisfaction).

### Method-Level Testing

With the `DBPool` interface, you can now test actual `DB` methods using mocks:

```go
func TestDB_UpsertFunction_InsertNewFunction(t *testing.T) {
    mock, err := pgxmock.NewPool()
    if err != nil {
        t.Fatalf("Failed to create mock pool: %v", err)
    }
    defer mock.Close()

    // Create DB instance with mock pool
    db := &DB{Pool: mock}

    // Set up mock expectations
    mock.ExpectBegin()
    mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
        WithArgs("test-function").
        WillReturnError(pgx.ErrNoRows)
    // ... more expectations

    // Test actual DB method
    result, err := db.UpsertFunction(ctx, "test-function", "description", []byte("binary"), envVars)
    if err != nil {
        t.Fatalf("UpsertFunction failed: %v", err)
    }

    // Verify result
    if result.ID != 1 {
        t.Errorf("Expected ID 1, got %d", result.ID)
    }
}
```

See `internal/database/query_test.go` for complete examples of method-level tests (tests prefixed with `TestDB_`).

## Interface-Based Testing (Service Layer)

The project now uses database operation interfaces to enable unit testing of service layers without requiring real database connections. This complements the SQL pattern testing approach used for the database query layer.

### Available Interfaces

The following interfaces are defined in `internal/database/query.go`:

- **`FunctionUpserter`** - For upserting functions (used by `DeploymentService`)
- **`FunctionMetadataGetter`** - For retrieving function metadata
- **`FunctionBinaryGetter`** - For retrieving function binaries
- **`FunctionEnvVarsGetter`** - For retrieving environment variables
- **`FunctionRepository`** - Combines all getter interfaces (used by `FunctionRunner`)

The concrete `*database.DB` type automatically implements all these interfaces (Go's implicit interface satisfaction).

### Service Layer Testing with Mocks

Services (`DeploymentService` and `FunctionRunner`) now accept interface parameters, enabling easy mocking for unit tests:

#### Example: Testing DeploymentService

```go
// Mock implementation
type mockFunctionUpserter struct {
    upsertFunc func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error)
}

func (m *mockFunctionUpserter) UpsertFunction(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
    if m.upsertFunc != nil {
        return m.upsertFunc(ctx, name, description, binary, envVars)
    }
    return nil, errors.New("mock not configured")
}

func TestDeploy_Success(t *testing.T) {
    mockDB := &mockFunctionUpserter{
        upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
            // Verify inputs
            if name != "test-function" {
                t.Errorf("Expected name 'test-function', got '%s'", name)
            }
            // Return mock result
            return &database.FunctionResult{
                ID:          1,
                Name:        name,
                Description: description,
                CreatedAt:   time.Now(),
                UpdatedAt:   time.Now(),
                IsUpdate:    false,
            }, nil
        },
    }

    service := deployer.New(mockDB)
    // ... test service methods
}
```

#### Example: Testing FunctionRunner

```go
// Mock implementation
type mockFunctionRepository struct {
    getMetadataFunc func(ctx context.Context, name string) (*database.FunctionMetadata, error)
    getBinaryFunc   func(ctx context.Context, id int) ([]byte, error)
    getEnvVarsFunc  func(ctx context.Context, id int) (map[string]string, error)
}

func (m *mockFunctionRepository) GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error) {
    if m.getMetadataFunc != nil {
        return m.getMetadataFunc(ctx, name)
    }
    return nil, errors.New("mock not configured")
}

// ... implement other interface methods

func TestRun_Success(t *testing.T) {
    mockDB := &mockFunctionRepository{
        getMetadataFunc: func(ctx context.Context, name string) (*database.FunctionMetadata, error) {
            return &database.FunctionMetadata{
                ID:        1,
                UpdatedAt: time.Now(),
            }, nil
        },
        getBinaryFunc: func(ctx context.Context, id int) ([]byte, error) {
            return []byte("binary data"), nil
        },
        getEnvVarsFunc: func(ctx context.Context, id int) (map[string]string, error) {
            return map[string]string{"KEY": "value"}, nil
        },
    }

    runner := runner.NewFunctionRunner(mockDB)
    // ... test runner methods
}
```

See `internal/server/service/deployer/deployer_test.go` and `internal/server/service/runner/runner_test.go` for complete examples.

### Relationship Between Testing Approaches

The project now supports three complementary testing approaches:

1. **SQL Pattern Tests** - Test SQL queries directly through pgxmock
   - Located in: `internal/database/query_test.go` (tests prefixed with `TestUpsertFunction_`, `TestGetFunctionMetadata_`, etc.)
   - Tests: SQL correctness, parameter binding, query structure
   - Does not test actual `DB` methods

2. **Method-Level Tests** - Test actual `DB` methods with mocks
   - Located in: `internal/database/query_test.go` (tests prefixed with `TestDB_`)
   - Tests: Method implementations, error handling, transaction logic, integration
   - Enabled by: `DBPool` interface

3. **Service Layer Tests** - Test service layer with mock implementations
   - Located in: `internal/server/service/*/..._test.go`
   - Tests: Service business logic, error handling, integration between components
   - Enabled by: Database operation interfaces (`FunctionUpserter`, `FunctionRepository`, etc.)

All three approaches are valuable:
- SQL pattern tests validate SQL query correctness and structure
- Method-level tests validate `DB` method implementations and error handling
- Service layer tests validate business logic and enable fast unit tests without database dependencies

### Integration Tests

Complement unit tests with integration tests using testcontainers or a test database:

```go
func TestUpsertFunction_Integration(t *testing.T) {
    // Set up test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)

    // Test actual DB methods
    result, err := db.UpsertFunction(ctx, name, description, binary, envVars)

    // Verify real database state
    // ...
}
```

## Conclusion

The project uses a comprehensive three-tier testing approach:

1. **SQL Pattern Tests** - Test SQL queries directly through pgxmock
   - Effective for: SQL correctness, parameter binding, query structure
   - Location: `internal/database/query_test.go` (tests prefixed with `TestUpsertFunction_`, `TestGetFunctionMetadata_`, etc.)

2. **Method-Level Tests** - Test actual `DB` methods with mocks
   - Effective for: Method implementations, error handling, transaction logic
   - Location: `internal/database/query_test.go` (tests prefixed with `TestDB_`)
   - Enabled by: `DBPool` interface

3. **Service Layer Tests** - Test service layer with mock implementations
   - Effective for: Service business logic, error handling, fast unit tests
   - Location: `internal/server/service/*/..._test.go`
   - Enabled by: Database operation interfaces (`FunctionUpserter`, `FunctionRepository`, etc.)

For comprehensive testing, combine:
- SQL pattern tests (SQL query correctness and structure)
- Method-level tests (`DB` method implementations and error handling)
- Service layer tests (business logic)
- Integration tests (end-to-end behavior with real database)
