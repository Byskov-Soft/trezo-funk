package deleter

import (
	"context"
	"fmt"
	"log"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/processmanager"
	"trezo-funk/internal/utils"
)


// ProcessStopper defines the interface for stopping processes.
// This allows the deletion service to stop processes before deletion.
type ProcessStopper interface {
	StopProcess(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error)
}

// ProcessChecker defines the interface for checking if a function is a process.
// This allows the deletion service to determine if a function needs to be stopped before deletion.
type ProcessChecker interface {
	GetFunctionMetadata(ctx context.Context, name string) (*database.FunctionMetadata, error)
	GetProcessPID(ctx context.Context, functionID int) (*int, error)
	GetProcessEnabled(ctx context.Context, functionID int) (*bool, error)
}

// DeletionService handles function deletion logic including database operations
// and filesystem cleanup. It can optionally stop running processes before deletion.
type DeletionService struct {
	db             database.FunctionDeleter
	processStopper ProcessStopper // Optional: nil if process management is not available
	processChecker ProcessChecker // Optional: nil if process management is not available
}

// New creates a new DeletionService instance.
func New(db database.FunctionDeleter) *DeletionService {
	return &DeletionService{db: db, processStopper: nil, processChecker: nil}
}

// NewWithProcessManagement creates a new DeletionService instance with process stopping capability.
func NewWithProcessManagement(db database.FunctionDeleter, processStopper ProcessStopper, processChecker ProcessChecker) *DeletionService {
	return &DeletionService{db: db, processStopper: processStopper, processChecker: processChecker}
}

// DeletionResult contains the result of a deletion operation.
type DeletionResult struct {
	FunctionID int  // Function ID that was deleted (0 if function didn't exist)
	Deleted    bool // True if function was deleted, false if it didn't exist
}

// DeletionError represents deletion errors.
type DeletionError struct {
	Type    string
	Message string
	Err     error
}

func (e *DeletionError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

// Delete removes a function by name, including database record and cached files.
// If the function is a running process, it will be stopped first.
// Returns success even if the function doesn't exist (idempotent behavior).
// Filesystem cleanup errors are logged but don't fail the operation.
// Process stop errors are logged but don't fail the deletion (best-effort cleanup).
func (ds *DeletionService) Delete(ctx context.Context, functionName string) (*DeletionResult, error) {
	// Check if this is a process and stop it if running
	if ds.processChecker != nil && ds.processStopper != nil {
		if err := ds.stopProcessIfRunning(ctx, functionName); err != nil {
			// Log error but continue with deletion (best-effort cleanup)
			log.Printf("Warning: Failed to stop process for function '%s' before deletion: %v", functionName, err)
		}
	}

	// Delete function from database
	functionID, err := ds.db.DeleteFunction(ctx, functionName)
	if err != nil {
		return nil, &DeletionError{
			Type:    "Database",
			Message: "failed to delete function from database",
			Err:     err,
		}
	}

	// If function didn't exist, return success with Deleted=false
	if functionID == 0 {
		return &DeletionResult{
			FunctionID: 0,
			Deleted:    false,
		}, nil
	}

	// Cleanup filesystem (best-effort, don't fail on errors)
	if err := utils.CleanupFunctionFiles(functionID); err != nil {
		// Log error but don't fail the deletion
		log.Printf("Warning: Failed to cleanup files for function ID %d: %v", functionID, err)
	}

	return &DeletionResult{
		FunctionID: functionID,
		Deleted:    true,
	}, nil
}

// stopProcessIfRunning checks if a function is a running process and stops it.
// Returns nil if the function is not a process, not running, or successfully stopped.
// Returns an error only if stopping fails (but deletion should continue anyway).
func (ds *DeletionService) stopProcessIfRunning(ctx context.Context, functionName string) error {
	// Get function metadata to check if it exists
	metadata, err := ds.processChecker.GetFunctionMetadata(ctx, functionName)
	if err != nil {
		// Function doesn't exist - not an error, just return nil
		return nil
	}

	// Check if function is a process (has PID or enabled flag)
	pid, err := ds.processChecker.GetProcessPID(ctx, metadata.ID)
	if err != nil {
		// Error checking PID - log but don't fail
		log.Printf("Warning: Failed to check process PID for function '%s': %v", functionName, err)
		return nil
	}

	enabled, err := ds.processChecker.GetProcessEnabled(ctx, metadata.ID)
	if err != nil {
		// Error checking enabled - log but don't fail
		log.Printf("Warning: Failed to check process enabled status for function '%s': %v", functionName, err)
		return nil
	}

	// Check if this is a process (has PID or enabled flag set)
	isProcess := pid != nil || enabled != nil
	if !isProcess {
		// Not a process, nothing to stop
		return nil
	}

	// Check if process is running
	if pid == nil {
		// Process exists but is not running, nothing to stop
		return nil
	}

	// Process is running, stop it
	log.Printf("Stopping running process for function '%s' (ID: %d, PID: %d) before deletion", functionName, metadata.ID, *pid)
	_, err = ds.processStopper.StopProcess(ctx, functionName)
	if err != nil {
		// Log error but return it so caller can decide whether to continue
		return fmt.Errorf("failed to stop process: %w", err)
	}

	return nil
}

