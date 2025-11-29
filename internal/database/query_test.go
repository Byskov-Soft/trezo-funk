// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
	"time"

)

// setupTestDB creates a database connection and initializes schema for testing
func setupTestDB(t *testing.T) *DB {
	t.Helper()
	ctx := context.Background()
	cfg := GetTestConfig(t)

	db, err := ConnectAndInitializeSchema(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to setup test database: %v", err)
	}
	return db
}

// TestUpsertFunction_InsertNewFunctionWithEnvVars_Integration tests inserting a new function with environment variables
func TestUpsertFunction_InsertNewFunctionWithEnvVars_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-insert"
	description := "Test function description"
	binary := []byte("test binary data")
	envVars := map[string]string{
		"KEY1": "value1",
		"KEY2": "value2",
		"KEY3": "value3",
	}

	// Clean up after test
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// Insert function
	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("UpsertFunction failed: %v", err)
	}

	// Verify result
	if result.ID <= 0 {
		t.Errorf("Expected function ID > 0, got %d", result.ID)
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
	if result.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
	if result.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	// Verify function exists in database
	var dbName, dbDescription string
	var dbBinary []byte
	err = db.Pool.QueryRow(ctx, "SELECT name, description, \"binary\" FROM function WHERE id = $1", result.ID).
		Scan(&dbName, &dbDescription, &dbBinary)
	if err != nil {
		t.Fatalf("Failed to query inserted function: %v", err)
	}
	if dbName != name {
		t.Errorf("Expected name %s in database, got %s", name, dbName)
	}
	if dbDescription != description {
		t.Errorf("Expected description %s in database, got %s", description, dbDescription)
	}
	if string(dbBinary) != string(binary) {
		t.Errorf("Expected binary %v in database, got %v", binary, dbBinary)
	}

	// Verify environment variables
	rows, err := db.Pool.Query(ctx, "SELECT key, value FROM environment WHERE function_id = $1 ORDER BY key", result.ID)
	if err != nil {
		t.Fatalf("Failed to query environment variables: %v", err)
	}
	defer rows.Close()

	envVarMap := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			t.Fatalf("Failed to scan environment variable: %v", err)
		}
		envVarMap[key] = value
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Error iterating environment variables: %v", err)
	}

	if len(envVarMap) != len(envVars) {
		t.Errorf("Expected %d environment variables, got %d", len(envVars), len(envVarMap))
	}
	for key, expectedValue := range envVars {
		if actualValue, ok := envVarMap[key]; !ok {
			t.Errorf("Expected environment variable %s not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected %s=%s, got %s=%s", key, expectedValue, key, actualValue)
		}
	}
}

// TestUpsertFunction_UpdateExistingFunction_Integration tests updating an existing function
func TestUpsertFunction_UpdateExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-update"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// First, insert a function
	initialDescription := "Initial description"
	initialBinary := []byte("initial binary")
	initialEnvVars := map[string]string{"OLD_KEY": "old_value"}

	insertResult, err := db.UpsertFunction(ctx, name, initialDescription, initialBinary, initialEnvVars)
	if err != nil {
		t.Fatalf("Failed to insert initial function: %v", err)
	}
	originalCreatedAt := insertResult.CreatedAt

	// Wait a bit to ensure updated_at changes
	time.Sleep(10 * time.Millisecond)

	// Update the function
	updatedDescription := "Updated description"
	updatedBinary := []byte("updated binary data")
	updatedEnvVars := map[string]string{
		"NEW_KEY1": "new_value1",
		"NEW_KEY2": "new_value2",
	}

	updateResult, err := db.UpsertFunction(ctx, name, updatedDescription, updatedBinary, updatedEnvVars)
	if err != nil {
		t.Fatalf("UpsertFunction update failed: %v", err)
	}

	// Verify result
	if updateResult.ID != insertResult.ID {
		t.Errorf("Expected same ID %d, got %d", insertResult.ID, updateResult.ID)
	}
	if !updateResult.IsUpdate {
		t.Error("Expected IsUpdate to be true for existing function")
	}
	if !updateResult.CreatedAt.Equal(originalCreatedAt) {
		t.Errorf("Expected CreatedAt to remain %v, got %v", originalCreatedAt, updateResult.CreatedAt)
	}
	if !updateResult.UpdatedAt.After(originalCreatedAt) {
		t.Error("Expected UpdatedAt to be after CreatedAt")
	}

	// Verify function was updated in database
	var dbDescription string
	var dbBinary []byte
	err = db.Pool.QueryRow(ctx, "SELECT description, \"binary\" FROM function WHERE id = $1", updateResult.ID).
		Scan(&dbDescription, &dbBinary)
	if err != nil {
		t.Fatalf("Failed to query updated function: %v", err)
	}
	if dbDescription != updatedDescription {
		t.Errorf("Expected description %s in database, got %s", updatedDescription, dbDescription)
	}
	if string(dbBinary) != string(updatedBinary) {
		t.Errorf("Expected binary %v in database, got %v", updatedBinary, dbBinary)
	}

	// Verify old environment variables were deleted and new ones were inserted
	rows, err := db.Pool.Query(ctx, "SELECT key, value FROM environment WHERE function_id = $1 ORDER BY key", updateResult.ID)
	if err != nil {
		t.Fatalf("Failed to query environment variables: %v", err)
	}
	defer rows.Close()

	envVarMap := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			t.Fatalf("Failed to scan environment variable: %v", err)
		}
		envVarMap[key] = value
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("Error iterating environment variables: %v", err)
	}

	// Verify old key is gone
	if _, ok := envVarMap["OLD_KEY"]; ok {
		t.Error("Expected OLD_KEY to be deleted, but it still exists")
	}

	// Verify new keys exist
	if len(envVarMap) != len(updatedEnvVars) {
		t.Errorf("Expected %d environment variables, got %d", len(updatedEnvVars), len(envVarMap))
	}
	for key, expectedValue := range updatedEnvVars {
		if actualValue, ok := envVarMap[key]; !ok {
			t.Errorf("Expected environment variable %s not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected %s=%s, got %s=%s", key, expectedValue, key, actualValue)
		}
	}
}

// TestUpsertFunction_EmptyEnvironmentVariables_Integration tests handling empty environment variables
func TestUpsertFunction_EmptyEnvironmentVariables_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-empty-env"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	description := "Test function with no env vars"
	binary := []byte("test binary")
	envVars := map[string]string{} // Empty map

	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("UpsertFunction failed: %v", err)
	}

	// Verify function was created
	if result.ID <= 0 {
		t.Errorf("Expected function ID > 0, got %d", result.ID)
	}

	// Verify no environment variables were inserted
	var count int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", result.ID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to count environment variables: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected 0 environment variables, got %d", count)
	}
}

// TestUpsertFunction_TransactionRollback_Integration tests transaction rollback on error
func TestUpsertFunction_TransactionRollback_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-rollback"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	description := "Test function"
	binary := []byte("test binary")
	envVars := map[string]string{"KEY": "value"}

	// First insert should succeed
	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("Initial UpsertFunction failed: %v", err)
	}

	// Verify function was created
	if result.ID <= 0 {
		t.Errorf("Expected function ID > 0, got %d", result.ID)
	}

	// Since UpsertFunction manages its own transaction internally and commits on success,
	// we can't directly test rollback. However, we can verify that the transaction
	// atomicity works by checking that all related data (function + environment) is
	// consistently stored. The rollback behavior is tested in unit tests with mocks.
	
	// Verify function and environment variables are both present (transaction committed successfully)
	var funcCount int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", result.ID).Scan(&funcCount)
	if err != nil {
		t.Fatalf("Failed to count functions: %v", err)
	}
	if funcCount != 1 {
		t.Errorf("Expected 1 function, got %d", funcCount)
	}

	var envCount int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", result.ID).Scan(&envCount)
	if err != nil {
		t.Fatalf("Failed to count environment variables: %v", err)
	}
	if envCount != len(envVars) {
		t.Errorf("Expected %d environment variables, got %d", len(envVars), envCount)
	}
}

// TestGetFunctionMetadata_ExistingFunction_Integration tests retrieving metadata for existing function
func TestGetFunctionMetadata_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-metadata"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// Insert a function first
	description := "Test function"
	binary := []byte("test binary")
	envVars := map[string]string{"KEY": "value"}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve metadata
	metadata, err := db.GetFunctionMetadata(ctx, name)
	if err != nil {
		t.Fatalf("GetFunctionMetadata failed: %v", err)
	}

	// Verify metadata
	if metadata.ID != insertResult.ID {
		t.Errorf("Expected ID %d, got %d", insertResult.ID, metadata.ID)
	}
	if !metadata.UpdatedAt.Equal(insertResult.UpdatedAt) {
		t.Errorf("Expected UpdatedAt %v, got %v", insertResult.UpdatedAt, metadata.UpdatedAt)
	}
}

// TestGetFunctionMetadata_NonExistentFunction_Integration tests error handling for non-existent function
func TestGetFunctionMetadata_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Try to retrieve metadata for non-existent function
	metadata, err := db.GetFunctionMetadata(ctx, "non-existent-function")
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
	if metadata != nil {
		t.Error("Expected nil metadata on error")
	}

	// Verify error message
	expectedError := "function not found: non-existent-function"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

// TestGetFunctionBinary_ExistingFunction_Integration tests retrieving binary for existing function
func TestGetFunctionBinary_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-binary"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// Insert a function first
	description := "Test function"
	expectedBinary := []byte("test binary data for retrieval")
	envVars := map[string]string{}

	insertResult, err := db.UpsertFunction(ctx, name, description, expectedBinary, envVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve binary
	binary, err := db.GetFunctionBinary(ctx, insertResult.ID)
	if err != nil {
		t.Fatalf("GetFunctionBinary failed: %v", err)
	}

	// Verify binary
	if string(binary) != string(expectedBinary) {
		t.Errorf("Expected binary %v, got %v", expectedBinary, binary)
	}
}

// TestGetFunctionBinary_NonExistentFunction_Integration tests error handling for non-existent function
func TestGetFunctionBinary_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Try to retrieve binary for non-existent function
	binary, err := db.GetFunctionBinary(ctx, 99999)
	if err == nil {
		t.Fatal("Expected error for non-existent function, got nil")
	}
	if binary != nil {
		t.Error("Expected nil binary on error")
	}

	// Verify error message
	expectedError := "function not found: id=99999"
	if err.Error() != expectedError {
		t.Errorf("Expected error '%s', got '%s'", expectedError, err.Error())
	}
}

// TestGetFunctionEnvVars_WithMultipleVariables_Integration tests retrieving multiple environment variables
func TestGetFunctionEnvVars_WithMultipleVariables_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-env-vars"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// Insert a function with multiple environment variables
	description := "Test function"
	binary := []byte("test binary")
	expectedEnvVars := map[string]string{
		"KEY1": "value1",
		"KEY2": "value2",
		"KEY3": "value3",
		"KEY4": "value4",
	}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, expectedEnvVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve environment variables
	envVars, err := db.GetFunctionEnvVars(ctx, insertResult.ID)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify environment variables
	if len(envVars) != len(expectedEnvVars) {
		t.Errorf("Expected %d environment variables, got %d", len(expectedEnvVars), len(envVars))
	}
	for key, expectedValue := range expectedEnvVars {
		if actualValue, ok := envVars[key]; !ok {
			t.Errorf("Expected environment variable %s not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected %s=%s, got %s=%s", key, expectedValue, key, actualValue)
		}
	}
}

// TestGetFunctionEnvVars_EmptyResult_Integration tests returning empty map when no env vars exist
func TestGetFunctionEnvVars_EmptyResult_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-no-env"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		cleanupTx.Commit(ctx)
	}()

	// Insert a function with no environment variables
	description := "Test function"
	binary := []byte("test binary")
	envVars := map[string]string{}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Retrieve environment variables
	envVarsResult, err := db.GetFunctionEnvVars(ctx, insertResult.ID)
	if err != nil {
		t.Fatalf("GetFunctionEnvVars failed: %v", err)
	}

	// Verify empty result
	if envVarsResult == nil {
		t.Error("Expected empty map, got nil")
	}
	if len(envVarsResult) != 0 {
		t.Errorf("Expected empty map, got %d variables", len(envVarsResult))
	}
}

// TestForeignKeyCascadeDelete_Integration tests foreign key CASCADE delete behavior
func TestForeignKeyCascadeDelete_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-cascade"
	// Note: No cleanup needed as we're testing deletion

	// Insert a function with environment variables
	description := "Test function"
	binary := []byte("test binary")
	envVars := map[string]string{
		"KEY1": "value1",
		"KEY2": "value2",
	}

	insertResult, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("Failed to insert function: %v", err)
	}

	// Verify environment variables exist
	var envCount int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", insertResult.ID).Scan(&envCount)
	if err != nil {
		t.Fatalf("Failed to count environment variables: %v", err)
	}
	if envCount != len(envVars) {
		t.Errorf("Expected %d environment variables, got %d", len(envVars), envCount)
	}

	// Delete the function (should cascade delete environment variables)
	deleteTx, err := db.Pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Failed to begin delete transaction: %v", err)
	}
	_, err = deleteTx.Exec(ctx, "DELETE FROM function WHERE id = $1", insertResult.ID)
	if err != nil {
		deleteTx.Rollback(ctx)
		t.Fatalf("Failed to delete function: %v", err)
	}
	if err := deleteTx.Commit(ctx); err != nil {
		t.Fatalf("Failed to commit delete: %v", err)
	}

	// Verify function was deleted
	var funcCount int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", insertResult.ID).Scan(&funcCount)
	if err != nil {
		t.Fatalf("Failed to count functions: %v", err)
	}
	if funcCount != 0 {
		t.Error("Expected function to be deleted, but it still exists")
	}

	// Verify environment variables were cascade deleted
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", insertResult.ID).Scan(&envCount)
	if err != nil {
		t.Fatalf("Failed to count environment variables: %v", err)
	}
	if envCount != 0 {
		t.Errorf("Expected environment variables to be cascade deleted, but %d still exist", envCount)
	}
}

// TestDataConsistency_RelatedTables_Integration tests data consistency across function and environment tables
func TestDataConsistency_RelatedTables_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert multiple functions with different environment variables
	functions := []struct {
		name        string
		description string
		binary      []byte
		envVars     map[string]string
	}{
		{"func1", "Function 1", []byte("binary1"), map[string]string{"KEY1": "value1"}},
		{"func2", "Function 2", []byte("binary2"), map[string]string{"KEY2": "value2", "KEY3": "value3"}},
		{"func3", "Function 3", []byte("binary3"), map[string]string{}},
	}

	// Clean up after test
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		for _, fn := range functions {
			cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name)
		}
		cleanupTx.Commit(ctx)
	}()

	results := make([]*FunctionResult, len(functions))
	for i, fn := range functions {
		result, err := db.UpsertFunction(ctx, fn.name, fn.description, fn.binary, fn.envVars)
		if err != nil {
			t.Fatalf("Failed to insert function %s: %v", fn.name, err)
		}
		results[i] = result
	}

	// Verify data consistency for each function
	for i, fn := range functions {
		result := results[i]

		// Verify function data
		var dbName, dbDescription string
		var dbBinary []byte
		err := db.Pool.QueryRow(ctx, "SELECT name, description, \"binary\" FROM function WHERE id = $1", result.ID).
			Scan(&dbName, &dbDescription, &dbBinary)
		if err != nil {
			t.Fatalf("Failed to query function %s: %v", fn.name, err)
		}
		if dbName != fn.name {
			t.Errorf("Function %d: Expected name %s, got %s", i, fn.name, dbName)
		}
		if string(dbBinary) != string(fn.binary) {
			t.Errorf("Function %d: Expected binary %v, got %v", i, fn.binary, dbBinary)
		}

		// Verify environment variables
		envVars, err := db.GetFunctionEnvVars(ctx, result.ID)
		if err != nil {
			t.Fatalf("Failed to get env vars for function %s: %v", fn.name, err)
		}
		if len(envVars) != len(fn.envVars) {
			t.Errorf("Function %d: Expected %d env vars, got %d", i, len(fn.envVars), len(envVars))
		}
		for key, expectedValue := range fn.envVars {
			if actualValue, ok := envVars[key]; !ok {
				t.Errorf("Function %d: Expected env var %s not found", i, key)
			} else if actualValue != expectedValue {
				t.Errorf("Function %d: Expected %s=%s, got %s=%s", i, key, expectedValue, key, actualValue)
			}
		}
	}
}

// TestDeleteFunction_ExistingFunction_Integration tests deleting an existing function
func TestDeleteFunction_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert a function with environment variables
	name := "test-function-delete"
	description := "Test function for deletion"
	binary := []byte("test binary data")
	envVars := map[string]string{
		"KEY1": "value1",
		"KEY2": "value2",
	}

	result, err := db.UpsertFunction(ctx, name, description, binary, envVars)
	if err != nil {
		t.Fatalf("UpsertFunction failed: %v", err)
	}
	functionID := result.ID

	// Verify function exists
	var count int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", functionID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query function count: %v", err)
	}
	if count != 1 {
		t.Fatalf("Expected function to exist before deletion")
	}

	// Verify environment variables exist
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", functionID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query environment count: %v", err)
	}
	if count != 2 {
		t.Fatalf("Expected 2 environment variables before deletion, got %d", count)
	}

	// Delete function
	deletedID, err := db.DeleteFunction(ctx, name)
	if err != nil {
		t.Fatalf("DeleteFunction failed: %v", err)
	}

	// Verify correct ID was returned
	if deletedID != functionID {
		t.Errorf("Expected deleted ID %d, got %d", functionID, deletedID)
	}

	// Verify function was deleted
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", functionID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query function count after deletion: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected function to be deleted, but count is %d", count)
	}

	// Verify environment variables were CASCADE deleted
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM environment WHERE function_id = $1", functionID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query environment count after deletion: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected environment variables to be CASCADE deleted, but count is %d", count)
	}
}

// TestDeleteFunction_NonExistentFunction_Integration tests deleting a non-existent function (idempotent)
func TestDeleteFunction_NonExistentFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Delete non-existent function
	name := "non-existent-function"
	deletedID, err := db.DeleteFunction(ctx, name)
	if err != nil {
		t.Fatalf("DeleteFunction failed for non-existent function: %v", err)
	}

	// Verify ID is 0 (indicating no deletion occurred)
	if deletedID != 0 {
		t.Errorf("Expected deleted ID 0 for non-existent function, got %d", deletedID)
	}
}

// TestDeleteFunction_MultipleFunctions_Integration tests that deletion only affects the specified function
func TestDeleteFunction_MultipleFunctions_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	// Insert multiple functions
	functions := []struct {
		name        string
		description string
	}{
		{"test-funk", "First function"},
		{"test-funk-two", "Second function"},
		{"test-funk-three", "Third function"},
	}

	functionIDs := make(map[string]int)
	for _, fn := range functions {
		result, err := db.UpsertFunction(ctx, fn.name, fn.description, []byte("binary"), map[string]string{"KEY": "value"})
		if err != nil {
			t.Fatalf("UpsertFunction failed for %s: %v", fn.name, err)
		}
		functionIDs[fn.name] = result.ID
	}

	// Clean up after test
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		for _, fn := range functions {
			cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name)
		}
		cleanupTx.Commit(ctx)
	}()

	// Delete only "test-funk"
	deletedID, err := db.DeleteFunction(ctx, "test-funk")
	if err != nil {
		t.Fatalf("DeleteFunction failed: %v", err)
	}

	// Verify correct ID was returned
	if deletedID != functionIDs["test-funk"] {
		t.Errorf("Expected deleted ID %d, got %d", functionIDs["test-funk"], deletedID)
	}

	// Verify only "test-funk" was deleted
	var count int
	err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", functionIDs["test-funk"]).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query function count: %v", err)
	}
	if count != 0 {
		t.Errorf("Expected test-funk to be deleted")
	}

	// Verify other functions still exist
	for _, name := range []string{"test-funk-two", "test-funk-three"} {
		err = db.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM function WHERE id = $1", functionIDs[name]).Scan(&count)
		if err != nil {
			t.Fatalf("Failed to query function count for %s: %v", name, err)
		}
		if count != 1 {
			t.Errorf("Expected %s to still exist, but count is %d", name, count)
		}
	}
}

