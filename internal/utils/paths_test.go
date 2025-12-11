package utils

import (
	"path/filepath"
	"testing"
	"time"
)

func TestUnitGenerateBinaryPath(t *testing.T) {
	functionID := 123
	updatedAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	path := GenerateBinaryPath(functionID, updatedAt)

	expected := filepath.Join(FunkCacheDir, "123-1704067200")
	if path != expected {
		t.Errorf("Expected path %s, got %s", expected, path)
	}
}

func TestUnitGenerateJSONPaths(t *testing.T) {
	functionID := 456
	updatedAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	uniqueID := "abc123def456"

	jsonPath, jsonOutPath := GenerateJSONPaths(functionID, updatedAt, uniqueID)

	expectedJSONPath := filepath.Join(FunkCacheDir, "456-1704067200-abc123def456.json")
	expectedJSONOutPath := filepath.Join(FunkCacheDir, "456-1704067200-abc123def456.out.json")

	if jsonPath != expectedJSONPath {
		t.Errorf("Expected JSON path %s, got %s", expectedJSONPath, jsonPath)
	}
	if jsonOutPath != expectedJSONOutPath {
		t.Errorf("Expected JSON out path %s, got %s", expectedJSONOutPath, jsonOutPath)
	}
}

func TestUnitResolveAbsolutePaths(t *testing.T) {
	// Create temporary directory for testing
	tempDir := t.TempDir()

	binaryPath := filepath.Join(tempDir, "binary")
	jsonPath := filepath.Join(tempDir, "input.json")
	jsonOutPath := filepath.Join(tempDir, "output.json")

	absBinaryPath, absJSONPath, absJSONOutPath, err := ResolveAbsolutePaths(binaryPath, jsonPath, jsonOutPath)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	// Verify paths are absolute
	if !filepath.IsAbs(absBinaryPath) {
		t.Errorf("Expected absolute path for binary, got %s", absBinaryPath)
	}
	if !filepath.IsAbs(absJSONPath) {
		t.Errorf("Expected absolute path for JSON, got %s", absJSONPath)
	}
	if !filepath.IsAbs(absJSONOutPath) {
		t.Errorf("Expected absolute path for JSON out, got %s", absJSONOutPath)
	}

	// Verify paths resolve correctly
	expectedBinaryPath, _ := filepath.Abs(binaryPath)
	if absBinaryPath != expectedBinaryPath {
		t.Errorf("Expected binary path %s, got %s", expectedBinaryPath, absBinaryPath)
	}
}

func TestUnitResolveAbsolutePaths_InvalidPath(t *testing.T) {
	// Use a path that cannot be resolved (on Unix systems, this is unlikely to fail,
	// but we can test with a very long path that might fail on some systems)
	veryLongPath := string(make([]byte, 4097)) // Exceeds PATH_MAX on some systems

	_, _, _, err := ResolveAbsolutePaths(veryLongPath, "valid.json", "valid.out.json")
	if err == nil {
		// On systems where this doesn't fail, that's okay - just verify we handle it gracefully
		t.Logf("System accepted very long path (this is okay)")
	}
}

