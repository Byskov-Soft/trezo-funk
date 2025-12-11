// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

// TestGetFunctionBinary_ExistingFunction_Integration tests retrieving binary for existing function
func TestIntGetFunctionBinary_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-binary"
	defer func() {
		cleanupTx, err := db.Pool.Begin(ctx)
		if err != nil {
			t.Logf("Failed to begin cleanup transaction: %v", err)
			return
		}
		if _, err := cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name); err != nil {
			t.Logf("Failed to delete function during cleanup: %v", err)
		}
		if err := cleanupTx.Commit(ctx); err != nil {
			t.Logf("Failed to commit cleanup transaction: %v", err)
		}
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
func TestIntGetFunctionBinary_NonExistentFunction_Integration(t *testing.T) {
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

