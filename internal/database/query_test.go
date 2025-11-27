package database

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"
)

// TestUpsertFunction_InsertNewFunction tests the SQL pattern for inserting a new function
func TestUpsertFunction_InsertNewFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Test function description"
	binary := []byte("test binary data")
	envVars := map[string]string{"KEY1": "value1", "KEY2": "value2"}

	// Mock transaction begin
	mock.ExpectBegin()

	// Mock check for existing function - returns no rows
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	// Mock insert new function
	createdAt := time.Now()
	updatedAt := time.Now()
	mock.ExpectQuery(`INSERT INTO function \(name, description, "binary", created_at, updated_at\)
			 VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\)
			 RETURNING id, created_at, updated_at`).
		WithArgs(name, description, binary).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))

	// Mock insert environment variables
	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "KEY1", "value1").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "KEY2", "value2").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	// Mock transaction commit
	mock.ExpectCommit()

	// Test the SQL pattern by executing through mock directly
	tx, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	// Check for existing function
	var existingID int
	var existingCreatedAt, existingUpdatedAt time.Time
	err = tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name).
		Scan(&existingID, &existingCreatedAt, &existingUpdatedAt)
	if err != pgx.ErrNoRows {
		t.Fatalf("Expected pgx.ErrNoRows, got %v", err)
	}

	// Insert new function
	var functionID int
	var createdAtResult, updatedAtResult time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO function (name, description, "binary", created_at, updated_at)
		 VALUES ($1, $2, $3, NOW(), NOW())
		 RETURNING id, created_at, updated_at`,
		name, description, binary).Scan(&functionID, &createdAtResult, &updatedAtResult)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Insert environment variables
	for key, value := range envVars {
		_, err = tx.Exec(ctx,
			"INSERT INTO environment (function_id, key, value) VALUES ($1, $2, $3)",
			functionID, key, value)
		if err != nil {
			t.Fatalf("Failed to insert environment variable %s: %v", key, err)
		}
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		t.Fatalf("Failed to commit transaction: %v", err)
	}

	// Verify the result structure matches expectations
	if functionID != 1 {
		t.Errorf("Expected function ID 1, got %d", functionID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestUpsertFunction_UpdateExistingFunction tests the SQL pattern for updating an existing function
func TestUpsertFunction_UpdateExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Updated description"
	binary := []byte("updated binary data")
	envVars := map[string]string{"NEW_KEY": "new_value"}

	// Mock transaction begin
	mock.ExpectBegin()

	// Mock check for existing function - returns existing function
	createdAt := time.Now().Add(-1 * time.Hour)
	updatedAt := time.Now().Add(-30 * time.Minute)
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))

	// Mock update function
	newUpdatedAt := time.Now()
	mock.ExpectQuery(`UPDATE function 
			 SET description = \$1, "binary" = \$2, updated_at = NOW\(\)
			 WHERE id = \$3
			 RETURNING created_at, updated_at`).
		WithArgs(description, binary, 1).
		WillReturnRows(pgxmock.NewRows([]string{"created_at", "updated_at"}).
			AddRow(createdAt, newUpdatedAt))

	// Mock delete existing environment variables
	mock.ExpectExec("DELETE FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 2))

	// Mock insert new environment variables
	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "NEW_KEY", "new_value").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	// Mock transaction commit
	mock.ExpectCommit()

	// Test the SQL pattern by executing through mock directly
	tx, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	// Check for existing function
	var existingID int
	var existingCreatedAt, existingUpdatedAt time.Time
	err = tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name).
		Scan(&existingID, &existingCreatedAt, &existingUpdatedAt)
	if err != nil {
		t.Fatalf("Expected existing function, got error: %v", err)
	}

	// Update function
	err = tx.QueryRow(ctx,
		`UPDATE function 
		 SET description = $1, "binary" = $2, updated_at = NOW()
		 WHERE id = $3
		 RETURNING created_at, updated_at`,
		description, binary, existingID).Scan(&existingCreatedAt, &existingUpdatedAt)
	if err != nil {
		t.Fatalf("Failed to update function: %v", err)
	}

	// Delete existing environment variables
	_, err = tx.Exec(ctx, "DELETE FROM environment WHERE function_id = $1", existingID)
	if err != nil {
		t.Fatalf("Failed to delete existing environment variables: %v", err)
	}

	// Insert new environment variables
	for key, value := range envVars {
		_, err = tx.Exec(ctx,
			"INSERT INTO environment (function_id, key, value) VALUES ($1, $2, $3)",
			existingID, key, value)
		if err != nil {
			t.Fatalf("Failed to insert environment variable %s: %v", key, err)
		}
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		t.Fatalf("Failed to commit transaction: %v", err)
	}

	// Verify this was an update
	if existingID != 1 {
		t.Errorf("Expected function ID 1, got %d", existingID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestUpsertFunction_EmptyEnvironmentVariables tests handling empty environment variables
func TestUpsertFunction_EmptyEnvironmentVariables(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Test function"
	binary := []byte("binary data")
	envVars := map[string]string{} // Empty map

	// Mock transaction begin
	mock.ExpectBegin()

	// Mock check for existing function - returns no rows
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	// Mock insert new function
	createdAt := time.Now()
	updatedAt := time.Now()
	mock.ExpectQuery(`INSERT INTO function \(name, description, "binary", created_at, updated_at\)
			 VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\)
			 RETURNING id, created_at, updated_at`).
		WithArgs(name, description, binary).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))

	// Mock transaction commit
	mock.ExpectCommit()

	// Test the SQL pattern by executing through mock directly
	tx, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	// Check for existing function
	var existingID int
	var existingCreatedAt, existingUpdatedAt time.Time
	err = tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name).
		Scan(&existingID, &existingCreatedAt, &existingUpdatedAt)
	if err != pgx.ErrNoRows {
		t.Fatalf("Expected pgx.ErrNoRows, got %v", err)
	}

	// Insert new function
	var functionID int
	var createdAtResult, updatedAtResult time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO function (name, description, "binary", created_at, updated_at)
		 VALUES ($1, $2, $3, NOW(), NOW())
		 RETURNING id, created_at, updated_at`,
		name, description, binary).Scan(&functionID, &createdAtResult, &updatedAtResult)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// No environment variables to insert since map is empty
	if len(envVars) != 0 {
		t.Errorf("Expected empty envVars map, got %d variables", len(envVars))
	}

	// Commit transaction
	err = tx.Commit(ctx)
	if err != nil {
		t.Fatalf("Failed to commit transaction: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestUpsertFunction_TransactionRollbackOnError tests transaction rollback on error
func TestUpsertFunction_TransactionRollbackOnError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Test function"
	binary := []byte("binary data")
	envVars := map[string]string{"KEY": "value"}

	// Mock transaction begin
	mock.ExpectBegin()

	// Mock check for existing function - returns no rows
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	// Mock insert new function - fails
	mock.ExpectQuery(`INSERT INTO function \(name, description, "binary", created_at, updated_at\)
			 VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\)
			 RETURNING id, created_at, updated_at`).
		WithArgs(name, description, binary).
		WillReturnError(errors.New("database error"))

	// Mock transaction rollback
	mock.ExpectRollback()

	// Test the SQL pattern by executing through mock directly
	tx, err := mock.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	// Check for existing function
	var existingID int
	var existingCreatedAt, existingUpdatedAt time.Time
	err = tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name).
		Scan(&existingID, &existingCreatedAt, &existingUpdatedAt)
	if err != pgx.ErrNoRows {
		t.Fatalf("Expected pgx.ErrNoRows, got %v", err)
	}

	// Insert new function - should fail
	var functionID int
	var createdAtResult, updatedAtResult time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO function (name, description, "binary", created_at, updated_at)
		 VALUES ($1, $2, $3, NOW(), NOW())
		 RETURNING id, created_at, updated_at`,
		name, description, binary).Scan(&functionID, &createdAtResult, &updatedAtResult)
	if err == nil {
		t.Error("Expected error inserting function, got nil")
	}

	// Verify envVars would be used if we got to this point
	if len(envVars) != 1 {
		t.Errorf("Expected 1 environment variable, got %d", len(envVars))
	}

	// Rollback transaction
	err = tx.Rollback(ctx)
	if err != nil {
		t.Fatalf("Failed to rollback transaction: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionMetadata_ExistingFunction tests retrieving metadata for existing function
func TestGetFunctionMetadata_ExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	updatedAt := time.Now()

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))

	// Test the SQL pattern by executing through mock directly
	var metadata FunctionMetadata
	err = mock.QueryRow(ctx,
		"SELECT id, updated_at FROM function WHERE name = $1",
		name).Scan(&metadata.ID, &metadata.UpdatedAt)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if metadata.ID != 1 {
		t.Errorf("Expected ID 1, got %d", metadata.ID)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionMetadata_NonExistentFunction tests error for non-existent function
func TestGetFunctionMetadata_NonExistentFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "non-existent-function"

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	// Test the SQL pattern by executing through mock directly
	var metadata FunctionMetadata
	err = mock.QueryRow(ctx,
		"SELECT id, updated_at FROM function WHERE name = $1",
		name).Scan(&metadata.ID, &metadata.UpdatedAt)

	if err == nil {
		t.Error("Expected error, got nil")
	}
	if err != pgx.ErrNoRows {
		t.Errorf("Expected pgx.ErrNoRows, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionBinary_ExistingFunction tests retrieving binary data correctly
func TestGetFunctionBinary_ExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1
	binaryData := []byte("function binary data")

	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow(binaryData))

	// Test the SQL pattern by executing through mock directly
	var result []byte
	err = mock.QueryRow(ctx,
		`SELECT "binary" FROM function WHERE id = $1`,
		id).Scan(&result)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if string(result) != string(binaryData) {
		t.Errorf("Expected binary data %s, got %s", string(binaryData), string(result))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionBinary_NonExistentFunction tests error for non-existent function
func TestGetFunctionBinary_NonExistentFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 999

	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(id).
		WillReturnError(pgx.ErrNoRows)

	// Test the SQL pattern by executing through mock directly
	var result []byte
	err = mock.QueryRow(ctx,
		`SELECT "binary" FROM function WHERE id = $1`,
		id).Scan(&result)

	if err == nil {
		t.Error("Expected error, got nil")
	}
	if err != pgx.ErrNoRows {
		t.Errorf("Expected pgx.ErrNoRows, got %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionEnvVars_WithVariables tests retrieving all environment variables
func TestGetFunctionEnvVars_WithVariables(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	rows := pgxmock.NewRows([]string{"key", "value"}).
		AddRow("KEY1", "value1").
		AddRow("KEY2", "value2").
		AddRow("KEY3", "value3")

	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(id).
		WillReturnRows(rows)

	// Test the SQL pattern by executing through mock directly
	dbRows, err := mock.Query(ctx,
		"SELECT key, value FROM environment WHERE function_id = $1",
		id)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer dbRows.Close()

	envVars := make(map[string]string)
	for dbRows.Next() {
		var key, value string
		if err := dbRows.Scan(&key, &value); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		envVars[key] = value
	}

	if err := dbRows.Err(); err != nil {
		t.Fatalf("Error iterating rows: %v", err)
	}

	if len(envVars) != 3 {
		t.Errorf("Expected 3 environment variables, got %d", len(envVars))
	}
	if envVars["KEY1"] != "value1" {
		t.Errorf("Expected KEY1=value1, got KEY1=%s", envVars["KEY1"])
	}
	if envVars["KEY2"] != "value2" {
		t.Errorf("Expected KEY2=value2, got KEY2=%s", envVars["KEY2"])
	}
	if envVars["KEY3"] != "value3" {
		t.Errorf("Expected KEY3=value3, got KEY3=%s", envVars["KEY3"])
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionEnvVars_NoVariables tests returning empty map when no env vars exist
func TestGetFunctionEnvVars_NoVariables(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	rows := pgxmock.NewRows([]string{"key", "value"})

	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(id).
		WillReturnRows(rows)

	// Test the SQL pattern by executing through mock directly
	dbRows, err := mock.Query(ctx,
		"SELECT key, value FROM environment WHERE function_id = $1",
		id)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer dbRows.Close()

	envVars := make(map[string]string)
	for dbRows.Next() {
		var key, value string
		if err := dbRows.Scan(&key, &value); err != nil {
			t.Fatalf("Failed to scan row: %v", err)
		}
		envVars[key] = value
	}

	if err := dbRows.Err(); err != nil {
		t.Fatalf("Error iterating rows: %v", err)
	}

	if len(envVars) != 0 {
		t.Errorf("Expected empty map, got %d variables", len(envVars))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionMetadata_QueryError tests error handling for query failures
func TestGetFunctionMetadata_QueryError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(errors.New("database error"))

	// Test the SQL pattern by executing through mock directly
	var metadata FunctionMetadata
	err = mock.QueryRow(ctx,
		"SELECT id, updated_at FROM function WHERE name = $1",
		name).Scan(&metadata.ID, &metadata.UpdatedAt)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionBinary_QueryError tests error handling for query failures
func TestGetFunctionBinary_QueryError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(id).
		WillReturnError(errors.New("database error"))

	// Test the SQL pattern by executing through mock directly
	var result []byte
	err = mock.QueryRow(ctx,
		`SELECT "binary" FROM function WHERE id = $1`,
		id).Scan(&result)

	if err == nil {
		t.Error("Expected error, got nil")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestGetFunctionEnvVars_QueryError tests error handling for query failures
func TestGetFunctionEnvVars_QueryError(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(id).
		WillReturnError(errors.New("database error"))

	// Test the SQL pattern by executing through mock directly
	dbRows, err := mock.Query(ctx,
		"SELECT key, value FROM environment WHERE function_id = $1",
		id)

	if err == nil {
		t.Error("Expected error, got nil")
	}
	if dbRows != nil {
		dbRows.Close()
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// ============================================================================
// Method-Level Tests
// These tests test actual DB methods (UpsertFunction, GetFunctionMetadata, etc.)
// using mocks, complementing the SQL pattern tests above.
// ============================================================================

// TestDB_UpsertFunction_InsertNewFunction tests the actual DB.UpsertFunction() method
func TestDB_UpsertFunction_InsertNewFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Test function description"
	binary := []byte("test binary data")
	envVars := map[string]string{"KEY1": "value1", "KEY2": "value2"}

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	createdAt := time.Now()
	updatedAt := time.Now()
	mock.ExpectQuery(`INSERT INTO function \(name, description, "binary", created_at, updated_at\)
			 VALUES \(\$1, \$2, \$3, NOW\(\), NOW\(\)\)
			 RETURNING id, created_at, updated_at`).
		WithArgs(name, description, binary).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))

	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "KEY1", "value1").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "KEY2", "value2").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	mock.ExpectCommit()

	// Test actual DB method
	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("UpsertFunction failed: %v", err)
	}

	// Verify result
	if result.ID != 1 {
		t.Errorf("Expected ID 1, got %d", result.ID)
	}
	if result.Name != name {
		t.Errorf("Expected name %s, got %s", name, result.Name)
	}
	if result.Description != description {
		t.Errorf("Expected description %s, got %s", description, result.Description)
	}
	if result.IsUpdate {
		t.Error("Expected IsUpdate to be false for new function")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_UpsertFunction_UpdateExistingFunction tests the actual DB.UpsertFunction() method for updates
func TestDB_UpsertFunction_UpdateExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "existing-function"
	description := "Updated description"
	binary := []byte("updated binary data")
	envVars := map[string]string{"KEY1": "newvalue1"}

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations for update scenario
	mock.ExpectBegin()
	createdAt := time.Now().Add(-24 * time.Hour)
	updatedAt := time.Now()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))

	mock.ExpectQuery(`UPDATE function 
			 SET description = \$1, "binary" = \$2, updated_at = NOW\(\)
			 WHERE id = \$3
			 RETURNING created_at, updated_at`).
		WithArgs(description, binary, 1).
		WillReturnRows(pgxmock.NewRows([]string{"created_at", "updated_at"}).
			AddRow(createdAt, updatedAt))

	mock.ExpectExec("DELETE FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	mock.ExpectExec("INSERT INTO environment \\(function_id, key, value\\) VALUES \\(\\$1, \\$2, \\$3\\)").
		WithArgs(1, "KEY1", "newvalue1").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	mock.ExpectCommit()

	// Test actual DB method
	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("UpsertFunction failed: %v", err)
	}

	// Verify result
	if result.ID != 1 {
		t.Errorf("Expected ID 1, got %d", result.ID)
	}
	if !result.IsUpdate {
		t.Error("Expected IsUpdate to be true for existing function")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_UpsertFunction_TransactionRollback tests transaction rollback in actual DB method
func TestDB_UpsertFunction_TransactionRollback(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"
	description := "Test description"
	binary := []byte("test binary")
	envVars := map[string]string{"KEY": "value"}

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations with error that triggers rollback
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	mock.ExpectQuery(`INSERT INTO function .*`).
		WithArgs(name, description, binary).
		WillReturnError(errors.New("database error"))

	mock.ExpectRollback()

	// Test actual DB method - should return error
	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on error")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionMetadata_ExistingFunction tests the actual DB.GetFunctionMetadata() method
func TestDB_GetFunctionMetadata_ExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "test-function"

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	updatedAt := time.Now()
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))

	// Test actual DB method
	metadata, err := db.GetFunctionMetadata(ctx, name)
	if err != nil {
		t.Fatalf("GetFunctionMetadata failed: %v", err)
	}

	// Verify result
	if metadata.ID != 1 {
		t.Errorf("Expected ID 1, got %d", metadata.ID)
	}
	if !metadata.UpdatedAt.Equal(updatedAt) {
		t.Errorf("Expected updated_at %v, got %v", updatedAt, metadata.UpdatedAt)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionMetadata_NonExistentFunction tests error handling in actual DB.GetFunctionMetadata() method
func TestDB_GetFunctionMetadata_NonExistentFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	name := "non-existent"

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs(name).
		WillReturnError(pgx.ErrNoRows)

	// Test actual DB method - should return error
	metadata, err := db.GetFunctionMetadata(ctx, name)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if metadata != nil {
		t.Error("Expected nil metadata on error")
	}
	if err.Error() != fmt.Sprintf("function not found: %s", name) {
		t.Errorf("Expected 'function not found' error, got: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionBinary_ExistingFunction tests the actual DB.GetFunctionBinary() method
func TestDB_GetFunctionBinary_ExistingFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1
	expectedBinary := []byte("test binary data")

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow(expectedBinary))

	// Test actual DB method
	binary, err := db.GetFunctionBinary(ctx, id)
	if err != nil {
		t.Fatalf("GetFunctionBinary failed: %v", err)
	}

	// Verify result
	if string(binary) != string(expectedBinary) {
		t.Errorf("Expected binary %v, got %v", expectedBinary, binary)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionBinary_NonExistentFunction tests error handling in actual DB.GetFunctionBinary() method
func TestDB_GetFunctionBinary_NonExistentFunction(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 999

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(id).
		WillReturnError(pgx.ErrNoRows)

	// Test actual DB method - should return error
	binary, err := db.GetFunctionBinary(ctx, id)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if binary != nil {
		t.Error("Expected nil binary on error")
	}
	if err.Error() != fmt.Sprintf("function not found: id=%d", id) {
		t.Errorf("Expected 'function not found' error, got: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionEnvVars_WithVariables tests the actual DB.GetFunctionEnvVars() method
func TestDB_GetFunctionEnvVars_WithVariables(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations
	rows := pgxmock.NewRows([]string{"key", "value"}).
		AddRow("KEY1", "value1").
		AddRow("KEY2", "value2")
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(id).
		WillReturnRows(rows)

	// Test actual DB method
	envVars, err := db.GetFunctionEnvVars(ctx, id)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify result
	if len(envVars) != 2 {
		t.Errorf("Expected 2 env vars, got %d", len(envVars))
	}
	if envVars["KEY1"] != "value1" {
		t.Errorf("Expected KEY1=value1, got KEY1=%s", envVars["KEY1"])
	}
	if envVars["KEY2"] != "value2" {
		t.Errorf("Expected KEY2=value2, got KEY2=%s", envVars["KEY2"])
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}

// TestDB_GetFunctionEnvVars_NoVariables tests empty result handling in actual DB.GetFunctionEnvVars() method
func TestDB_GetFunctionEnvVars_NoVariables(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	ctx := context.Background()
	id := 1

	// Create DB instance with mock pool
	db := &DB{Pool: mock}

	// Set up mock expectations - return empty rows
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(id).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	// Test actual DB method
	envVars, err := db.GetFunctionEnvVars(ctx, id)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify result - should be empty map, not nil
	if envVars == nil {
		t.Error("Expected empty map, got nil")
	}
	if len(envVars) != 0 {
		t.Errorf("Expected empty map, got %d variables", len(envVars))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("There were unfulfilled expectations: %v", err)
	}
}
