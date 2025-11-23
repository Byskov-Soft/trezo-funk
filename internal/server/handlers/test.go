package handlers

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

const testScriptPath = "/tmp/trezo-funk-test.sh"
const testScriptContent = "echo \"Hello trezo-funk-test\""

// Test is the test endpoint handler that executes a shell script
func Test() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create script file if it doesn't exist
		if err := ensureTestScript(); err != nil {
			http.Error(w, fmt.Sprintf("Failed to create test script: %v", err), http.StatusInternalServerError)
			return
		}

		// Execute the script
		cmd := exec.Command("/bin/sh", testScriptPath)
		output, err := cmd.Output()
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to execute script: %v", err), http.StatusInternalServerError)
			return
		}

		// Return the output
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write(output)
	}
}

// ensureTestScript creates the test script file if it doesn't exist
func ensureTestScript() error {
	// Check if file exists
	if _, err := os.Stat(testScriptPath); err == nil {
		// File exists, no need to create
		return nil
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(testScriptPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create file with content
	if err := os.WriteFile(testScriptPath, []byte(testScriptContent), 0755); err != nil {
		return fmt.Errorf("failed to write script file: %w", err)
	}

	return nil
}
