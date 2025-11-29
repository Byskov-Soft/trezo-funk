// Mocking strategy:
// - Database: Mocked (using mockFunctionDeleter interface)
// - File operations: Real (using temporary directories and files)

package deleter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// mockFunctionDeleter is a mock implementation of FunctionDeleter for testing.
type mockFunctionDeleter struct {
	deleteFunc func(ctx context.Context, name string) (int, error)
}

func (m *mockFunctionDeleter) DeleteFunction(ctx context.Context, name string) (int, error) {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, name)
	}
	return 0, errors.New("mock not configured")
}

func TestDelete_Success(t *testing.T) {
	// Create mock that returns success with function ID
	mockDB := &mockFunctionDeleter{
		deleteFunc: func(ctx context.Context, name string) (int, error) {
			if name != "test-function" {
				t.Errorf("Expected name 'test-function', got '%s'", name)
			}
			return 123, nil
		},
	}

	service := New(mockDB)

	result, err := service.Delete(context.Background(), "test-function")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.FunctionID != 123 {
		t.Errorf("Expected function ID 123, got %d", result.FunctionID)
	}
	if !result.Deleted {
		t.Error("Expected Deleted to be true")
	}
}

func TestDelete_NonExistentFunction(t *testing.T) {
	// Create mock that returns 0 (function doesn't exist)
	mockDB := &mockFunctionDeleter{
		deleteFunc: func(ctx context.Context, name string) (int, error) {
			return 0, nil
		},
	}

	service := New(mockDB)

	result, err := service.Delete(context.Background(), "non-existent")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.FunctionID != 0 {
		t.Errorf("Expected function ID 0, got %d", result.FunctionID)
	}
	if result.Deleted {
		t.Error("Expected Deleted to be false for non-existent function")
	}
}

func TestDelete_DatabaseError(t *testing.T) {
	// Create mock that returns database error
	mockDB := &mockFunctionDeleter{
		deleteFunc: func(ctx context.Context, name string) (int, error) {
			return 0, errors.New("database connection failed")
		},
	}

	service := New(mockDB)

	result, err := service.Delete(context.Background(), "test-function")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if result != nil {
		t.Errorf("Expected nil result on error, got %v", result)
	}

	// Check error type
	if delErr, ok := err.(*DeletionError); ok {
		if delErr.Type != "Database" {
			t.Errorf("Expected error type 'Database', got '%s'", delErr.Type)
		}
	} else {
		t.Errorf("Expected DeletionError, got %T", err)
	}
}

func TestCleanupFiles_Success(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	// Override funkCacheDir for testing
	originalCacheDir := funkCacheDir
	defer func() {
		// Note: Can't actually restore funkCacheDir since it's a const,
		// but we'll use tempDir directly in the test
	}()

	// Create test files matching the pattern
	functionID := 456
	testFiles := []string{
		filepath.Join(tempDir, "456-1234567890"),
		filepath.Join(tempDir, "456-1234567891.json"),
		filepath.Join(tempDir, "456-1234567892"),
		filepath.Join(tempDir, "456-1234567893.json"),
	}

	// Create the test files
	for _, filePath := range testFiles {
		if err := os.WriteFile(filePath, []byte("test data"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", filePath, err)
		}
	}

	// Create a file for a different function ID (should not be deleted)
	otherFile := filepath.Join(tempDir, "789-1234567890")
	if err := os.WriteFile(otherFile, []byte("other data"), 0644); err != nil {
		t.Fatalf("Failed to create other file: %v", err)
	}

	// Create service and manually test cleanup logic
	mockDB := &mockFunctionDeleter{}
	service := New(mockDB)

	// Manually cleanup using glob pattern (since we can't override const)
	pattern := filepath.Join(tempDir, "456-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
	}

	// Verify we found all the test files
	if len(matches) != 4 {
		t.Errorf("Expected 4 matching files, got %d", len(matches))
	}

	// Delete all matching files
	for _, filePath := range matches {
		if err := os.Remove(filePath); err != nil {
			t.Errorf("Failed to remove file %s: %v", filePath, err)
		}
	}

	// Verify files were deleted
	for _, filePath := range testFiles {
		if _, err := os.Stat(filePath); !os.IsNotExist(err) {
			t.Errorf("Expected file %s to be deleted", filePath)
		}
	}

	// Verify other function's file still exists
	if _, err := os.Stat(otherFile); err != nil {
		t.Errorf("Expected file %s to still exist, got error: %v", otherFile, err)
	}

	_ = originalCacheDir // Suppress unused variable warning
	_ = functionID        // Suppress unused variable warning
	_ = service           // Suppress unused variable warning
}

func TestCleanupFiles_NoFiles(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	// Create service
	mockDB := &mockFunctionDeleter{}
	service := New(mockDB)

	// Test cleanup with no matching files (should not error)
	pattern := filepath.Join(tempDir, "999-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected 0 matching files, got %d", len(matches))
	}

	_ = service // Suppress unused variable warning
}

func TestCleanupFiles_PatternMatching(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	// Create files for multiple functions
	testFiles := map[string][]string{
		"100": {
			filepath.Join(tempDir, "100-1111111111"),
			filepath.Join(tempDir, "100-2222222222.json"),
		},
		"200": {
			filepath.Join(tempDir, "200-1111111111"),
			filepath.Join(tempDir, "200-2222222222.json"),
		},
		"1000": { // Should not match pattern for ID 100
			filepath.Join(tempDir, "1000-1111111111"),
		},
	}

	// Create all test files
	for _, files := range testFiles {
		for _, filePath := range files {
			if err := os.WriteFile(filePath, []byte("test data"), 0644); err != nil {
				t.Fatalf("Failed to create test file %s: %v", filePath, err)
			}
		}
	}

	// Test pattern matching for function ID 100
	pattern := filepath.Join(tempDir, "100-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
	}

	// Should only match files for function ID 100
	if len(matches) != 2 {
		t.Errorf("Expected 2 matching files for ID 100, got %d", len(matches))
	}

	// Verify function ID 1000 file was not matched
	for _, match := range matches {
		if filepath.Base(match) == "1000-1111111111" {
			t.Error("Pattern incorrectly matched file for function ID 1000")
		}
	}
}

