package processrunner

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"trezo-funk/internal/binary"
	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/runtimeexec"
)

const processCacheDir = "/tmp/trezo-funk-processes"

// ProcessRunner handles spawning and managing long-running processes.
type ProcessRunner struct {
	db                 database.ProcessManager
	internalKeyManager *internalkeymanager.InternalKeyManager
	serverPort         int
	serverProtocol     string
	filesDir           string
}

// New creates a new ProcessRunner instance.
func New(db database.ProcessManager, ikm *internalkeymanager.InternalKeyManager, cfg *config.Config) *ProcessRunner {
	port := cfg.Server.Port
	if port == 0 {
		port = 8080 // Default fallback
	}
	return &ProcessRunner{
		db:                 db,
		internalKeyManager: ikm,
		serverPort:         port,
		serverProtocol:     "http", // Default to "http" for now, will support "https" when SSL is added
		filesDir:           cfg.ResolveFilesDir(),
	}
}

// StartProcess starts a long-running process for a function.
// It performs full binary validation, writes the binary to disk, spawns the process,
// and stores the PID in the database.
func (pr *ProcessRunner) StartProcess(ctx context.Context, functionID int, functionName string, binaryData []byte, envVars map[string]string) error {
	log.Printf("StartProcess called for function '%s' (ID: %d), binary size: %d bytes, env vars: %v", functionName, functionID, len(binaryData), envVars)

	if envVars == nil {
		envVars = make(map[string]string)
	}

	runtimeMode, err := runtimeexec.ResolveRuntimeMode(envVars)
	if err != nil {
		return fmt.Errorf("invalid runtime configuration: %w", err)
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(processCacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create process cache directory: %w", err)
	}
	log.Printf("Process cache directory ready: %s", processCacheDir)

	// Create a temporary file for the binary
	// Use function ID and timestamp for uniqueness
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	binaryPath := filepath.Join(processCacheDir, fmt.Sprintf("%d-%s", functionID, timestamp))

	// Resolve absolute path
	absPath, err := filepath.Abs(binaryPath)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path: %w", err)
	}
	binaryPath = absPath
	log.Printf("Writing binary to: %s", binaryPath)

	// Write binary to filesystem
	if err := os.WriteFile(binaryPath, binaryData, 0755); err != nil {
		return fmt.Errorf("failed to write binary file: %w", err)
	}
	log.Printf("Binary written successfully to %s", binaryPath)

	// Perform full binary validation using CheckBinary
	if runtimeexec.RequiresNativeBinaryValidation(runtimeMode) {
		checkResult, err := binary.CheckBinary(binaryPath)
		if err != nil {
			log.Printf("WARNING: Binary check failed: %v", err)
		} else if checkResult != nil {
			// Check for errors that would prevent execution
			if len(checkResult.Errors) > 0 {
				// Remove the binary file we just created
				os.Remove(binaryPath)
				return fmt.Errorf("binary validation failed: %v", checkResult.Errors)
			}
			// Log warnings but continue
			for _, warning := range checkResult.Warnings {
				log.Printf("Binary check warning for function %s: %s", functionName, warning)
			}
		}
	} else {
		log.Printf("Skipping native binary validation for runtime=%s", runtimeMode)
	}

	// Ensure file is executable
	if err := binary.EnsureExecutable(binaryPath); err != nil {
		os.Remove(binaryPath)
		return fmt.Errorf("failed to make binary executable: %w", err)
	}

	// Get internal key for this process (StartProcess is only called for processes)
	var internalKey string
	if pr.internalKeyManager != nil {
		var err error
		internalKey, err = pr.internalKeyManager.GetKey(functionID, functionName)
		if err != nil {
			os.Remove(binaryPath)
			return fmt.Errorf("failed to get internal key: %w", err)
		}
		// Add SRV_INTERNAL_KEY to environment variables
		envVars["SRV_INTERNAL_KEY"] = internalKey
	}

	// Add server-provided environment variables
	envVars["SRV_PROTOCOL"] = pr.serverProtocol
	envVars["SRV_PORT"] = strconv.Itoa(pr.serverPort)
	envVars["SRV_FILES_DIR"] = pr.filesDir

	// Build environment variables slice for exec.Cmd
	env := os.Environ() // Start with current environment
	envVarCount := 0
	for key, value := range envVars {
		// Pass all environment variables including metadata variables (META_TYPE, META_LOG_LEVEL, etc.)
		env = append(env, fmt.Sprintf("%s=%s", key, value))
		envVarCount++
	}
	log.Printf("Prepared %d environment variables for process (plus system env vars)", envVarCount)

	commandPath, commandArgs, err := runtimeexec.BuildCommand(runtimeMode, binaryPath, "")
	if err != nil {
		os.Remove(binaryPath)
		return fmt.Errorf("failed to build runtime command: %w", err)
	}

	// Spawn process detached (don't wait for it)
	cmd := exec.Command(commandPath, commandArgs...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	log.Printf("Starting process with runtime=%s: %s %v", runtimeMode, commandPath, commandArgs)
	// Start the process
	if err := cmd.Start(); err != nil {
		os.Remove(binaryPath)
		log.Printf("Failed to start process: %v", err)
		return fmt.Errorf("failed to start process: %w", err)
	}

	pid := cmd.Process.Pid
	log.Printf("Started long-running process for function '%s' (ID: %d) with PID: %d", functionName, functionID, pid)

	// Spawn a goroutine to reap the process when it exits (prevents zombie processes)
	// This must be done on the original cmd object, not os.FindProcess()
	go func() {
		waitErr := cmd.Wait()
		if waitErr != nil {
			log.Printf("Process %d (function '%s', ID: %d) exited with error: %v", pid, functionName, functionID, waitErr)
		} else {
			log.Printf("Process %d (function '%s', ID: %d) exited normally", pid, functionName, functionID)
		}

		// Release internal key if it was allocated
		if internalKey != "" && pr.internalKeyManager != nil {
			pr.internalKeyManager.ReleaseKey(internalKey)
		}

		// Clear PID from database when process exits
		// Use background context since the original context may be cancelled
		if err := pr.db.ClearProcessPID(context.Background(), functionID); err != nil {
			log.Printf("Failed to clear PID from database after process exit: %v", err)
		}
	}()

	// Store PID in database
	log.Printf("Storing PID %d in database for function ID %d", pid, functionID)
	if err := pr.db.UpdateProcessPID(ctx, functionID, &pid); err != nil {
		log.Printf("Failed to store PID in database: %v, killing process", err)
		// Try to kill the process we just started
		if killErr := cmd.Process.Kill(); killErr != nil {
			log.Printf("Failed to kill process after PID storage failure: %v", killErr)
		}
		os.Remove(binaryPath)
		return fmt.Errorf("failed to store process PID: %w", err)
	}
	log.Printf("Successfully stored PID %d in database for function '%s' (ID: %d)", pid, functionName, functionID)

	return nil
}

// StopProcess stops a running process by sending SIGTERM, then SIGKILL if needed.
// It also clears the PID from the database.
func (pr *ProcessRunner) StopProcess(ctx context.Context, functionID int, pid int) error {
	// Find the process
	process, err := os.FindProcess(pid)
	if err != nil {
		// Process not found, clear PID from database
		log.Printf("Process with PID %d not found, clearing from database", pid)
		if err := pr.db.ClearProcessPID(ctx, functionID); err != nil {
			return fmt.Errorf("failed to clear process PID: %w", err)
		}
		return nil
	}

	// Send SIGTERM for graceful shutdown
	log.Printf("Sending SIGTERM to process %d (function ID: %d)", pid, functionID)
	if err := process.Signal(syscall.SIGTERM); err != nil {
		// Process might already be dead
		log.Printf("Failed to send SIGTERM to process %d: %v", pid, err)
		// Clear PID from database
		if err := pr.db.ClearProcessPID(ctx, functionID); err != nil {
			return fmt.Errorf("failed to clear process PID: %w", err)
		}
		return nil
	}

	// Wait for graceful shutdown (5 second timeout)
	done := make(chan error, 1)
	go func() {
		_, err := process.Wait()
		done <- err
	}()

	select {
	case <-time.After(5 * time.Second):
		// Timeout - force kill with SIGKILL
		log.Printf("Process %d did not terminate within 5 seconds, sending SIGKILL", pid)
		if err := process.Signal(syscall.SIGKILL); err != nil {
			log.Printf("Failed to send SIGKILL to process %d: %v", pid, err)
		}
		// Wait a bit more for SIGKILL to take effect
		select {
		case <-done:
			// Process terminated
		case <-time.After(2 * time.Second):
			log.Printf("Process %d still running after SIGKILL", pid)
		}
	case err := <-done:
		if err != nil {
			log.Printf("Process %d terminated with error: %v", pid, err)
		} else {
			log.Printf("Process %d terminated gracefully", pid)
		}
	}

	// Clear PID from database
	if err := pr.db.ClearProcessPID(ctx, functionID); err != nil {
		return fmt.Errorf("failed to clear process PID: %w", err)
	}

	return nil
}
