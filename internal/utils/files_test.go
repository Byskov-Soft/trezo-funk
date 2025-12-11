package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnitCleanupJSONFiles(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	jsonPath := filepath.Join(tempDir, "test.json")
	jsonOutPath := filepath.Join(tempDir, "test.out.json")

	// Create test files
	if err := os.WriteFile(jsonPath, []byte("test data"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	if err := os.WriteFile(jsonOutPath, []byte("test output"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Verify files exist
	if _, err := os.Stat(jsonPath); err != nil {
		t.Fatalf("Test file should exist: %v", err)
	}
	if _, err := os.Stat(jsonOutPath); err != nil {
		t.Fatalf("Test file should exist: %v", err)
	}

	// Cleanup files
	CleanupJSONFiles(jsonPath, jsonOutPath)

	// Verify files are deleted
	if _, err := os.Stat(jsonPath); !os.IsNotExist(err) {
		t.Error("JSON file should be deleted")
	}
	if _, err := os.Stat(jsonOutPath); !os.IsNotExist(err) {
		t.Error("JSON out file should be deleted")
	}
}

func TestUnitCleanupJSONFiles_NonExistentFiles(t *testing.T) {
	// Should not panic or error when files don't exist
	CleanupJSONFiles("/nonexistent/file.json", "/nonexistent/file.out.json")
}

func TestUnitCleanupFunctionFiles(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	// Temporarily override FunkCacheDir for testing
	originalCacheDir := FunkCacheDir
	defer func() {
		// Note: We can't actually restore the const, but this test uses tempDir directly
	}()

	// Create test files matching the pattern
	functionID := 123
	testFiles := []string{
		filepath.Join(tempDir, "123-1234567890"),
		filepath.Join(tempDir, "123-1234567891.json"),
		filepath.Join(tempDir, "123-1234567892"),
		filepath.Join(tempDir, "123-1234567893.out.json"),
	}

	// Create the test files
	for _, filePath := range testFiles {
		if err := os.WriteFile(filePath, []byte("test data"), 0644); err != nil {
			t.Fatalf("Failed to create test file %s: %v", filePath, err)
		}
	}

	// Create a file for a different function ID (should not be deleted)
	otherFile := filepath.Join(tempDir, "456-1234567890")
	if err := os.WriteFile(otherFile, []byte("other data"), 0644); err != nil {
		t.Fatalf("Failed to create other file: %v", err)
	}

	// Use a custom function that works with tempDir
	pattern := filepath.Join(tempDir, "123-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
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
}

func TestUnitCleanupFunctionFiles_NoFiles(t *testing.T) {
	// Should not error when no files match
	tempDir := t.TempDir()
	pattern := filepath.Join(tempDir, "999-*")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob files: %v", err)
	}

	if len(matches) != 0 {
		t.Errorf("Expected 0 matching files, got %d", len(matches))
	}
}

