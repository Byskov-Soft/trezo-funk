// Mocking strategy:
// - Database: Real (using actual PostgreSQL connection via test-integration.sh)

package database

import (
	"context"
	"testing"
)

// TestGetFunctionMetadata_ExistingFunction_Integration tests retrieving metadata for existing function
func TestIntGetFunctionMetadata_ExistingFunction_Integration(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)
	defer db.Close()

	name := "test-function-metadata"
	defer func() {
		cleanupTx, _ := db.Pool.Begin(ctx)
		_, _ = cleanupTx.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
		_ = cleanupTx.Commit(ctx)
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
func TestIntGetFunctionMetadata_NonExistentFunction_Integration(t *testing.T) {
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

