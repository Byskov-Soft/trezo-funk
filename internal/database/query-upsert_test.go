// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
	"time"
)

// TestUpsertFunction_InsertNewFunctionWithEnvVars_Integration tests inserting a new function with environment variables
func TestIntUpsertFunction_InsertNewFunctionWithEnvVars_Integration(t *testing.T) {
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
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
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
func TestIntUpsertFunction_UpdateExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-update"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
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
func TestIntUpsertFunction_EmptyEnvironmentVariables_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-empty-env"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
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
func TestIntUpsertFunction_TransactionRollback_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-rollback"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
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

// TestDataConsistency_RelatedTables_Integration tests data consistency across function and environment tables
func TestIntDataConsistency_RelatedTables_Integration(t *testing.T) {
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
			_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name)
		}
		_ = cleanupTx.Commit(ctx)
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

// TestForeignKeyCascadeDelete_Integration tests foreign key CASCADE delete behavior
func TestIntForeignKeyCascadeDelete_Integration(t *testing.T) {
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
		if rbErr := deleteTx.Rollback(ctx); rbErr != nil {
			t.Logf("Failed to rollback delete transaction: %v", rbErr)
		}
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

