package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"trezo-funk/internal/database"
)

const funkCacheDir = "/tmp/trezo-funk"

// FunctionRunner handles function execution logic including binary caching,
// environment setup, process execution, and output validation.
type FunctionRunner struct {
	db database.FunctionRepository
}

// NewFunctionRunner creates a new FunctionRunner instance.
func NewFunctionRunner(db database.FunctionRepository) *FunctionRunner {
	return &FunctionRunner{db: db}
}

// ExecutionResult contains the result of function execution.
type ExecutionResult struct {
	Output   string // Validated JSON output
	Metadata *database.FunctionMetadata
}

// ExecutionError represents different types of execution errors.
type ExecutionError struct {
	Type    string
	Message string
	Err     error
}

func (e *ExecutionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Run executes a function with the given name and request data.
// It handles binary caching, environment setup, execution, and JSON validation.
func (fr *FunctionRunner) Run(ctx context.Context, functionName string, requestData map[string]interface{}) (*ExecutionResult, error) {
	// Query database for function metadata
	metadata, err := fr.db.GetFunctionMetadata(ctx, functionName)
	if err != nil {
		if err.Error() == fmt.Sprintf("function not found: %s", functionName) {
			return nil, &ExecutionError{
				Type:    "NotFound",
				Message: fmt.Sprintf("function not found: %s", functionName),
			}
		}
		return nil, &ExecutionError{
			Type:    "Database",
			Message: "failed to retrieve function metadata",
			Err:     err,
		}
	}

	// Setup binary and JSON file paths
	updateTimeStr := strconv.FormatInt(metadata.UpdatedAt.Unix(), 10)
	binaryPath := filepath.Join(funkCacheDir, fmt.Sprintf("%d-%s", metadata.ID, updateTimeStr))
	jsonPath := filepath.Join(funkCacheDir, fmt.Sprintf("%d-%s.json", metadata.ID, updateTimeStr))

	// Ensure cache directory exists
	if err := os.MkdirAll(funkCacheDir, 0755); err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: "failed to create cache directory",
			Err:     err,
		}
	}

	// Handle binary caching
	if err := fr.cacheBinary(ctx, metadata.ID, binaryPath); err != nil {
		return nil, err
	}

	// Extract and validate "data" field from request
	dataField, exists := requestData["data"]
	if !exists {
		return nil, &ExecutionError{
			Type:    "Validation",
			Message: "request body must contain 'data' field",
		}
	}

	// Serialize the "data" field value to JSON
	dataJSON, err := json.Marshal(dataField)
	if err != nil {
		return nil, &ExecutionError{
			Type:    "Serialization",
			Message: "failed to serialize data field",
			Err:     err,
		}
	}

	// Write JSON file with the data field value
	if err := os.WriteFile(jsonPath, dataJSON, 0644); err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: "failed to write JSON file",
			Err:     err,
		}
	}

	// Execute function and validate output
	output, err := fr.executeFunction(metadata.ID, binaryPath, jsonPath)
	if err != nil {
		return nil, err
	}

	return &ExecutionResult{
		Output:   output,
		Metadata: metadata,
	}, nil
}

// cacheBinary ensures the function binary is cached on the filesystem.
func (fr *FunctionRunner) cacheBinary(ctx context.Context, functionID int, binaryPath string) error {
	// Check if binary file exists, if not fetch from database
	if _, err := os.Stat(binaryPath); os.IsNotExist(err) {
		binaryData, err := fr.db.GetFunctionBinary(ctx, functionID)
		if err != nil {
			return &ExecutionError{
				Type:    "Database",
				Message: "failed to retrieve function binary",
				Err:     err,
			}
		}

		// Write binary to filesystem
		if err := os.WriteFile(binaryPath, binaryData, 0755); err != nil {
			return &ExecutionError{
				Type:    "FileSystem",
				Message: "failed to write binary file",
				Err:     err,
			}
		}
	}
	return nil
}

// executeFunction runs the binary and validates its output as JSON.
func (fr *FunctionRunner) executeFunction(functionID int, binaryPath, jsonPath string) (string, error) {
	// Retrieve environment variables from database
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	envVars, err := fr.db.GetFunctionEnvVars(ctx, functionID)
	if err != nil {
		return "", &ExecutionError{
			Type:    "Database",
			Message: "failed to retrieve environment variables",
			Err:     err,
		}
	}

	// Build environment variables slice for exec.Cmd
	env := os.Environ() // Start with current environment
	for key, value := range envVars {
		env = append(env, fmt.Sprintf("%s=%s", key, value))
	}

	// Execute binary with environment variables set
	cmd := exec.Command(binaryPath, jsonPath)
	cmd.Env = env

	// Capture STDOUT output from binary execution
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", &ExecutionError{
			Type:    "Execution",
			Message: "function execution failed",
			Err:     err,
		}
	}

	// Validate output as JSON
	outputStr := string(output)
	if !fr.isValidJSON(outputStr) {
		return "", &ExecutionError{
			Type:    "Validation",
			Message: "function output is not valid JSON",
		}
	}

	return outputStr, nil
}

// isValidJSON checks if a string is valid JSON.
func (fr *FunctionRunner) isValidJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}

// CleanupOldBinaries removes old binary files for a function, keeping only the latest version.
// This should be called after successful execution.
func (fr *FunctionRunner) CleanupOldBinaries(functionID int) {
	// Find all binaries matching pattern /tmp/trezo-funk/<id>-*
	pattern := filepath.Join(funkCacheDir, fmt.Sprintf("%d-*", functionID))
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return
	}

	// Filter out JSON files (we only want binary files)
	var binaryFiles []string
	for _, match := range matches {
		if filepath.Ext(match) != ".json" {
			binaryFiles = append(binaryFiles, match)
		}
	}

	// If there's only one or no files, nothing to clean up
	if len(binaryFiles) <= 1 {
		return
	}

	// Find the file with the latest update time (parsed from filename)
	var latestFile string
	var latestTime int64 = -1
	for _, file := range binaryFiles {
		// Extract filename without directory
		filename := filepath.Base(file)
		// Parse update time from filename: <id>-<update-time>
		var fileID int
		var updateTime int64
		_, err := fmt.Sscanf(filename, "%d-%d", &fileID, &updateTime)
		if err != nil {
			continue
		}
		if latestFile == "" || updateTime > latestTime {
			latestFile = file
			latestTime = updateTime
		}
	}

	// Remove all files except the latest
	for _, file := range binaryFiles {
		if file != latestFile {
			os.Remove(file)
			// Also remove corresponding JSON file if it exists
			jsonFile := file + ".json"
			os.Remove(jsonFile)
		}
	}
}
