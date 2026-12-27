package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"trezo-funk/internal/binary"
	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/runtimeexec"
	"trezo-funk/internal/utils"
)

// FunctionRunner handles function execution logic including binary caching,
// environment setup, process execution, and output validation.
type FunctionRunner struct {
	db                 database.FunctionRepository
	timeout            time.Duration
	internalKeyManager *internalkeymanager.InternalKeyManager
	serverPort         int
	serverProtocol     string
	filesDir           string
}

// NewFunctionRunner creates a new FunctionRunner instance.
func NewFunctionRunner(db database.FunctionRepository, cfg *config.Config, ikm *internalkeymanager.InternalKeyManager) *FunctionRunner {
	timeout := cfg.Server.FunctionExecutionTimeout
	if timeout == 0 {
		timeout = 30 * time.Second // Default fallback
	}
	port := cfg.Server.Port
	if port == 0 {
		port = 8080 // Default fallback
	}
	return &FunctionRunner{
		db:                 db,
		timeout:            timeout,
		internalKeyManager: ikm,
		serverPort:         port,
		serverProtocol:     "http", // Default to "http" for now, will support "https" when SSL is added
		filesDir:           cfg.ResolveFilesDir(),
	}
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
	Output  string // Optional: function output even when execution fails
	Status  int    // 4XX requested by the function through its exit code, 0 otherwise
}

// Exit codes 100-199 ask for HTTP status 400-499. An exit status has only 8 bits,
// so a function cannot exit with the HTTP status itself.
const (
	clientErrorExitMin = 100
	clientErrorExitMax = 199
	clientErrorOffset  = 300
)

func clientErrorStatus(waitErr error) int {
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		if code := exitErr.ExitCode(); code >= clientErrorExitMin && code <= clientErrorExitMax {
			return code + clientErrorOffset
		}
	}
	return 0
}

func (e *ExecutionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Run executes a function with the given name and request data.
// It handles binary caching, environment setup, execution, and JSON validation.
// If userID is provided (non-empty), it will be injected as SRV_USER_ID environment variable.
func (fr *FunctionRunner) Run(ctx context.Context, functionName string, requestData map[string]interface{}, userID string) (*ExecutionResult, error) {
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

	// Generate paths for binary and JSON files
	binaryPath := utils.GenerateBinaryPath(metadata.ID, metadata.UpdatedAt)
	uniqueID := utils.GenerateUniqueID()
	jsonPath, jsonOutPath := utils.GenerateJSONPaths(metadata.ID, metadata.UpdatedAt, uniqueID)

	// Resolve absolute paths
	binaryPath, jsonPath, jsonOutPath, err = utils.ResolveAbsolutePaths(binaryPath, jsonPath, jsonOutPath)
	if err != nil {
		return nil, err
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(utils.FunkCacheDir, 0755); err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: fmt.Sprintf("failed to create cache directory: %s", utils.FunkCacheDir),
			Err:     err,
		}
	}

	// Create JSON input file
	if err := createJSONInputFile(jsonPath, requestData); err != nil {
		return nil, err
	}

	// The payload is not logged, as it may hold secrets such as passwords
	log.Printf("Executing function '%s' (ID: %d)", functionName, metadata.ID)

	// Execute function and validate output with timeout
	output, err := fr.executeFunction(ctx, metadata.ID, binaryPath, jsonPath, jsonOutPath, functionName, userID)
	if err != nil {
		// Clean up temporary files on error
		utils.CleanupJSONFiles(jsonPath, jsonOutPath)
		return nil, err
	}

	// Clean up temporary input/output files after successful execution
	utils.CleanupJSONFiles(jsonPath, jsonOutPath)

	return &ExecutionResult{
		Output:   output,
		Metadata: metadata,
	}, nil
}

// RunWithFilePath executes a function with a file path passed directly as command-line argument.
// This is used for file upload handlers where the uploaded file (any type: PNG, CSV, JSON, etc.)
// is passed directly to the handler function, not wrapped in JSON.
// If userID is provided (non-empty), it will be injected as SRV_USER_ID environment variable.
func (fr *FunctionRunner) RunWithFilePath(
	ctx context.Context,
	functionName string,
	filePath string,
	userID string,
	extraEnv map[string]string,
) (*ExecutionResult, error) {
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

	// Generate paths for binary and JSON output file
	binaryPath := utils.GenerateBinaryPath(metadata.ID, metadata.UpdatedAt)
	uniqueID := utils.GenerateUniqueID()
	_, jsonOutPath := utils.GenerateJSONPaths(metadata.ID, metadata.UpdatedAt, uniqueID)

	// Resolve absolute paths
	binaryPath, _, jsonOutPath, err = utils.ResolveAbsolutePaths(binaryPath, "", jsonOutPath)
	if err != nil {
		return nil, err
	}

	// Resolve absolute path for uploaded file
	filePath, err = filepath.Abs(filePath)
	if err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: fmt.Sprintf("failed to resolve file path: %s", filePath),
			Err:     err,
		}
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(utils.FunkCacheDir, 0755); err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: fmt.Sprintf("failed to create cache directory: %s", utils.FunkCacheDir),
			Err:     err,
		}
	}

	log.Printf("Executing function '%s' (ID: %d) with file path: %s", functionName, metadata.ID, filePath)

	// Execute function with file path as argument
	output, err := fr.executeFunctionWithFilePath(
		ctx,
		metadata.ID,
		binaryPath,
		filePath,
		jsonOutPath,
		functionName,
		userID,
		extraEnv,
	)
	if err != nil {
		return nil, err
	}

	return &ExecutionResult{
		Output:   output,
		Metadata: metadata,
	}, nil
}

// getFunctionEnvironment retrieves environment variables from database.
func (fr *FunctionRunner) getFunctionEnvironment(ctx context.Context, functionID int) (map[string]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	envVars, err := fr.db.GetFunctionEnvVars(ctx, functionID)
	if err != nil {
		return nil, &ExecutionError{
			Type:    "Database",
			Message: "failed to retrieve environment variables",
			Err:     err,
		}
	}

	return envVars, nil
}

// readAndValidateOutput reads output file and validates it as JSON.
func readAndValidateOutput(jsonOutPath, functionName string, functionID int) (string, error) {
	// Read output from the output file
	outputData, err := os.ReadFile(jsonOutPath)
	if err != nil {
		if os.IsNotExist(err) {
			return "", &ExecutionError{
				Type:    "Validation",
				Message: fmt.Sprintf("function did not write output file (SRV_JSON_OUT=%s)", jsonOutPath),
			}
		}
		return "", &ExecutionError{
			Type:    "FileSystem",
			Message: "failed to read function output file",
			Err:     err,
		}
	}

	// Validate output as JSON
	outputStr := string(outputData)
	if !utils.IsValidJSON(outputStr) {
		// Write invalid output to stderr for inspection
		if outputStr == "" {
			log.Printf("Function '%s' (ID: %d) returned invalid JSON output: [EMPTY OUTPUT]", functionName, functionID)
		} else {
			log.Printf("Function '%s' (ID: %d) returned invalid JSON output (length: %d bytes)", functionName, functionID, len(outputStr))
		}
		return "", &ExecutionError{
			Type:    "Validation",
			Message: "function output is not valid JSON",
		}
	}

	return outputStr, nil
}

// executeFunction runs the binary and validates its output as JSON from the output file.
func (fr *FunctionRunner) executeFunction(ctx context.Context, functionID int, binaryPath, jsonPath, jsonOutPath, functionName, userID string) (string, error) {
	// Ensure binary exists and is ready for execution
	if err := fr.ensureBinaryReadyForExecution(functionID, binaryPath); err != nil {
		return "", err
	}

	// Retrieve environment variables from database
	envVars, err := fr.getFunctionEnvironment(ctx, functionID)
	if err != nil {
		return "", err
	}
	if envVars == nil {
		envVars = make(map[string]string)
	}

	// Get internal key and inject it as SRV_INTERNAL_KEY environment variable
	if fr.internalKeyManager != nil {
		internalKey, err := fr.internalKeyManager.GetKey(functionID, functionName)
		if err != nil {
			return "", &ExecutionError{
				Type:    "InternalKey",
				Message: "failed to get internal key",
				Err:     err,
			}
		}
		envVars["SRV_INTERNAL_KEY"] = internalKey

		// Release key after execution completes (use defer for cleanup)
		defer fr.internalKeyManager.ReleaseKey(internalKey)
	}

	// Inject user ID as SRV_USER_ID environment variable if provided
	if userID != "" {
		envVars["SRV_USER_ID"] = userID
	}

	// Log environment variable keys (debug level)
	envKeys := make([]string, 0, len(envVars))
	for k := range envVars {
		envKeys = append(envKeys, k)
	}
	utils.Debug("Function '%s' (ID: %d) environment variables: %v", functionName, functionID, envKeys)

	// Execute the binary (function writes output to SRV_JSON_OUT file) with timeout
	if err := fr.runBinary(ctx, binaryPath, jsonPath, jsonOutPath, envVars, functionName); err != nil {
		// Even if execution failed, try to read output file if it exists
		// This allows functions to return error details in SRV_JSON_OUT
		if output, readErr := readAndValidateOutput(jsonOutPath, functionName, functionID); readErr == nil {
			// Output file exists and is valid JSON, include it in the error
			if execErr, ok := err.(*ExecutionError); ok {
				execErr.Output = output
				return "", execErr
			}
			// If error is not ExecutionError, wrap it
			return "", &ExecutionError{
				Type:    "Execution",
				Message: err.Error(),
				Err:     err,
				Output:  output,
			}
		}
		// No valid output file, return original error
		return "", err
	}

	// Read and validate output
	return readAndValidateOutput(jsonOutPath, functionName, functionID)
}

// executeFunctionWithFilePath runs the binary with a file path as argument (not JSON).
// The function must write its JSON output to the file specified in SRV_JSON_OUT environment variable.
func (fr *FunctionRunner) executeFunctionWithFilePath(
	ctx context.Context,
	functionID int,
	binaryPath, filePath, jsonOutPath, functionName, userID string,
	extraEnv map[string]string,
) (string, error) {
	// Ensure binary exists and is ready for execution
	if err := fr.ensureBinaryReadyForExecution(functionID, binaryPath); err != nil {
		return "", err
	}

	// Retrieve environment variables from database
	envVars, err := fr.getFunctionEnvironment(ctx, functionID)
	if err != nil {
		return "", err
	}
	if envVars == nil {
		envVars = make(map[string]string)
	}

	// Get internal key and inject it as SRV_INTERNAL_KEY environment variable
	if fr.internalKeyManager != nil {
		internalKey, err := fr.internalKeyManager.GetKey(functionID, functionName)
		if err != nil {
			return "", &ExecutionError{
				Type:    "InternalKey",
				Message: "failed to get internal key",
				Err:     err,
			}
		}
		envVars["SRV_INTERNAL_KEY"] = internalKey

		// Release key after execution completes (use defer for cleanup)
		defer fr.internalKeyManager.ReleaseKey(internalKey)
	}

	// Inject user ID as SRV_USER_ID environment variable if provided
	if userID != "" {
		envVars["SRV_USER_ID"] = userID
	}
	for k, v := range extraEnv {
		envVars[k] = v
	}

	// Log environment variable keys (debug level)
	envKeys := make([]string, 0, len(envVars))
	for k := range envVars {
		envKeys = append(envKeys, k)
	}
	utils.Debug("Function '%s' (ID: %d) environment variables: %v", functionName, functionID, envKeys)

	// Execute the binary with file path as argument (function writes output to SRV_JSON_OUT file) with timeout
	if err := fr.runBinary(ctx, binaryPath, filePath, jsonOutPath, envVars, functionName); err != nil {
		// Even if execution failed, try to read output file if it exists
		// This allows functions to return error details in SRV_JSON_OUT
		if output, readErr := readAndValidateOutput(jsonOutPath, functionName, functionID); readErr == nil {
			// Output file exists and is valid JSON, include it in the error
			if execErr, ok := err.(*ExecutionError); ok {
				execErr.Output = output
				return "", execErr
			}
			// If error is not ExecutionError, wrap it
			return "", &ExecutionError{
				Type:    "Execution",
				Message: err.Error(),
				Err:     err,
				Output:  output,
			}
		}
		// No valid output file, return original error
		return "", err
	}

	// Read and validate output
	return readAndValidateOutput(jsonOutPath, functionName, functionID)
}

// ensureBinaryReadyForExecution ensures the binary is ready for execution.
// If the file doesn't exist, it fetches from DB, writes to disk, and performs
// comprehensive filesystem checks (everything NOT checked in-memory during deployment).
// If the file exists, it does nothing (let it fail if there's a problem).
func (fr *FunctionRunner) ensureBinaryReadyForExecution(functionID int, binaryPath string) error {
	// Check if file exists
	if checkBinaryExists(binaryPath) {
		// File exists, do nothing - let it fail if there's a problem
		return nil
	}

	// File doesn't exist - fetch from DB, write to disk, and do comprehensive filesystem checks
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	binaryData, err := fr.fetchAndWriteBinary(ctx, functionID, binaryPath)
	if err != nil {
		return err
	}

	// Perform comprehensive filesystem checks
	if err := validateBinaryOnFilesystem(binaryPath); err != nil {
		return err
	}

	utils.Debug("Binary instantiated on filesystem: %s (size: %d bytes)", binaryPath, len(binaryData))
	return nil
}

// setupCommandPipes sets up stdout/stderr pipes for command execution.
func setupCommandPipes(cmd *exec.Cmd) (io.ReadCloser, io.ReadCloser, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, nil, &ExecutionError{
			Type:    "Execution",
			Message: "failed to create stdout pipe",
			Err:     err,
		}
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, nil, &ExecutionError{
			Type:    "Execution",
			Message: "failed to create stderr pipe",
			Err:     err,
		}
	}

	return stdout, stderr, nil
}

// captureCommandOutput reads stdout/stderr in parallel.
func captureCommandOutput(functionName string, stdout, stderr io.ReadCloser) ([]byte, []byte, error) {
	var stdoutData, stderrData []byte
	var stdoutErr, stderrErr error
	done := make(chan bool, 2)

	go func() {
		stdoutData, stdoutErr = io.ReadAll(stdout)
		done <- true
	}()

	go func() {
		stderrData, stderrErr = io.ReadAll(stderr)
		done <- true
	}()

	// Wait for stdout/stderr reading to complete
	<-done
	<-done

	// Check for read errors
	if stdoutErr != nil {
		utils.Debug("Failed to read stdout: %v", stdoutErr)
	}
	if stderrErr != nil {
		utils.Debug("Failed to read stderr: %v", stderrErr)
	}

	// Log any stdout/stderr output from the function (info level - this is the function's own logging)
	if len(stdoutData) > 0 {
		utils.Info("%s stdout:\n%s", functionName, string(stdoutData))
	}
	if len(stderrData) > 0 {
		utils.Info("%s stderr:\n%s", functionName, string(stderrData))
	}

	return stdoutData, stderrData, nil
}

// checkExecutionResult validates timeout and exit status.
func (fr *FunctionRunner) checkExecutionResult(execCtx context.Context, waitErr error) error {
	// Check if execution timed out
	// exec.CommandContext automatically kills the process (SIGKILL) when context times out
	if execCtx.Err() == context.DeadlineExceeded {
		log.Printf("Function execution exceeded timeout of %v, process was automatically terminated", fr.timeout)
		return &ExecutionError{
			Type:    "Timeout",
			Message: fmt.Sprintf("function execution exceeded maximum allowed time of %v", fr.timeout),
			Err:     execCtx.Err(),
		}
	}

	// Check if command failed
	if waitErr != nil {
		log.Printf("Function execution failed: %v", waitErr)
		return &ExecutionError{
			Type:    "Execution",
			Message: "function execution failed",
			Err:     waitErr,
			Status:  clientErrorStatus(waitErr),
		}
	}

	return nil
}

// runBinary executes the binary with the given arguments and environment variables.
// The function must write its JSON output to the file specified in SRV_JSON_OUT environment variable.
// stdout/stderr are captured separately for logging purposes.
// The execution is subject to a timeout configured in FunctionRunner.
func (fr *FunctionRunner) runBinary(ctx context.Context, binaryPath, jsonPath, jsonOutPath string, envVars map[string]string, functionName string) error {
	// Create a context with timeout for function execution
	execCtx, cancel := context.WithTimeout(ctx, fr.timeout)
	defer cancel()

	runtimeMode, err := runtimeexec.ResolveRuntimeMode(envVars)
	if err != nil {
		return &ExecutionError{
			Type:    "Validation",
			Message: "invalid runtime configuration",
			Err:     err,
		}
	}

	commandPath, commandArgs, err := runtimeexec.BuildCommand(runtimeMode, binaryPath, jsonPath)
	if err != nil {
		return &ExecutionError{
			Type:    "Execution",
			Message: "failed to build runtime command",
			Err:     err,
		}
	}

	// Build environment variables slice for exec.Cmd
	env := utils.BuildCommandEnvironment(envVars, jsonOutPath, fr.serverProtocol, fr.serverPort, fr.filesDir)

	// Execute binary with environment variables set and timeout context
	cmd := exec.CommandContext(execCtx, commandPath, commandArgs...)
	cmd.Env = env

	// Log exact command for debugging (debug level)
	utils.Debug("Executing command: %s %v (runtime=%s)", commandPath, commandArgs, runtimeMode)
	utils.Debug("Command path: %s", cmd.Path)
	utils.Debug("Command args: %v", cmd.Args)
	utils.Debug("SRV_JSON_OUT environment variable: %s", jsonOutPath)
	utils.Debug("Working directory: %s", cmd.Dir)
	if cmd.Dir == "" {
		if wd, err := os.Getwd(); err == nil {
			utils.Debug("Current working directory: %s", wd)
		}
	}

	// Set up stdout/stderr pipes
	stdout, stderr, err := setupCommandPipes(cmd)
	if err != nil {
		return err
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return &ExecutionError{
			Type:    "Execution",
			Message: "failed to start function execution",
			Err:     err,
		}
	}

	// Capture stdout/stderr output in parallel
	_, _, err = captureCommandOutput(functionName, stdout, stderr)
	if err != nil {
		return err
	}

	// Wait for command to complete or timeout
	// Note: exec.CommandContext automatically sends SIGKILL to the process
	// when the context times out, so we don't need to explicitly kill it
	waitErr := cmd.Wait()

	// Check execution result
	return fr.checkExecutionResult(execCtx, waitErr)
}

// createJSONInputFile validates data field, serializes to JSON, and writes file.
func createJSONInputFile(jsonPath string, requestData map[string]interface{}) error {
	// Extract and validate "data" field from request
	dataField, exists := requestData["data"]
	if !exists {
		return &ExecutionError{
			Type:    "Validation",
			Message: "request body must contain 'data' field",
		}
	}

	// Serialize the "data" field value to JSON
	dataJSON, err := json.Marshal(dataField)
	if err != nil {
		return &ExecutionError{
			Type:    "Serialization",
			Message: "failed to serialize data field",
			Err:     err,
		}
	}

	// Write JSON file with the data field value
	if err := os.WriteFile(jsonPath, dataJSON, 0644); err != nil {
		return &ExecutionError{
			Type:    "FileSystem",
			Message: "failed to write JSON file",
			Err:     err,
		}
	}

	return nil
}

// checkBinaryExists checks if the binary file exists on the filesystem.
func checkBinaryExists(binaryPath string) bool {
	_, err := os.Stat(binaryPath)
	return err == nil
}

// fetchAndWriteBinary retrieves binary from database and writes it to disk.
func (fr *FunctionRunner) fetchAndWriteBinary(ctx context.Context, functionID int, binaryPath string) ([]byte, error) {
	binaryData, err := fr.db.GetFunctionBinary(ctx, functionID)
	if err != nil {
		return nil, &ExecutionError{
			Type:    "Database",
			Message: "failed to retrieve function binary",
			Err:     err,
		}
	}

	if len(binaryData) == 0 {
		return nil, &ExecutionError{
			Type:    "Validation",
			Message: "binary data from database is empty",
		}
	}

	// Write binary to filesystem (cold start - may be slow)
	if err := os.WriteFile(binaryPath, binaryData, 0755); err != nil {
		return nil, &ExecutionError{
			Type:    "FileSystem",
			Message: "failed to write binary file",
			Err:     err,
		}
	}

	return binaryData, nil
}

// validateBinaryOnFilesystem performs comprehensive filesystem checks on the binary.
func validateBinaryOnFilesystem(binaryPath string) error {
	// Perform comprehensive filesystem checks (architecture, dependencies, interpreter, etc.)
	// These are checks that require the file to be on disk, not done during in-memory validation
	checkResult, err := binary.CheckBinary(binaryPath)
	if err != nil {
		utils.Warn("Binary check failed: %v", err)
	} else if checkResult != nil {
		// Log all diagnostic information (debug level)
		for _, warning := range checkResult.Warnings {
			utils.Debug("Binary check warning: %s", warning)
		}
		for _, checkErr := range checkResult.Errors {
			utils.Error("Binary check error: %s", checkErr)
		}
	}

	// Ensure file is executable
	if err := binary.EnsureExecutable(binaryPath); err != nil {
		return &ExecutionError{
			Type:    "FileSystem",
			Message: err.Error(),
			Err:     err,
		}
	}

	return nil
}

// CleanupOldBinaries removes old binary files for a function, keeping only the latest version.
// This should be called after successful execution.
func (fr *FunctionRunner) CleanupOldBinaries(functionID int) {
	// Find all binaries matching pattern /tmp/trezo-funk/<id>-*
	pattern := filepath.Join(utils.FunkCacheDir, fmt.Sprintf("%d-*", functionID))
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
