// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

// TestDeleteFunction_ExistingFunction_Integration tests deleting an existing function
func TestIntDeleteFunction_ExistingFunction_Integration(t *testing.T) {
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
func TestIntDeleteFunction_NonExistentFunction_Integration(t *testing.T) {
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
func TestIntDeleteFunction_MultipleFunctions_Integration(t *testing.T) {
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
		cleanupTx, err := db.Pool.Begin(ctx)
		if err != nil {
			t.Logf("Failed to begin cleanup transaction: %v", err)
			return
		}
		for _, fn := range functions {
			if _, err := cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", fn.name); err != nil {
				t.Logf("Failed to delete function %s during cleanup: %v", fn.name, err)
			}
		}
		if err := cleanupTx.Commit(ctx); err != nil {
			t.Logf("Failed to commit cleanup transaction: %v", err)
		}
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

