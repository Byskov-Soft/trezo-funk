package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// CleanupJSONFiles removes temporary JSON files.
func CleanupJSONFiles(jsonPath, jsonOutPath string) {
	os.Remove(jsonPath)
	os.Remove(jsonOutPath)
}

// CleanupFunctionFiles removes all cached binary and JSON files for a function.
// Uses glob pattern to match all versions of the function's files.
func CleanupFunctionFiles(functionID int) error {
	// Pattern matches: /tmp/trezo-funk/<id>-* (binaries and JSON files)
	pattern := filepath.Join(FunkCacheDir, fmt.Sprintf("%d-*", functionID))

	// Find all matching files
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to glob files: %w", err)
	}

	// Delete all matching files
	for _, filePath := range matches {
		if err := os.Remove(filePath); err != nil {
			// Log individual file errors but continue with other files
			// Note: We can't use log here as utils should have minimal dependencies
			// Caller should log if needed
			_ = err // Ignore individual file removal errors
		}
	}

	return nil
}

