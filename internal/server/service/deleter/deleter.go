package deleter

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"trezo-funk/internal/database"
)

const funkCacheDir = "/tmp/trezo-funk"

// DeletionService handles function deletion logic including database operations
// and filesystem cleanup.
type DeletionService struct {
	db database.FunctionDeleter
}

// New creates a new DeletionService instance.
func New(db database.FunctionDeleter) *DeletionService {
	return &DeletionService{db: db}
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
// Returns success even if the function doesn't exist (idempotent behavior).
// Filesystem cleanup errors are logged but don't fail the operation.
func (ds *DeletionService) Delete(ctx context.Context, functionName string) (*DeletionResult, error) {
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
	if err := ds.cleanupFiles(functionID); err != nil {
		// Log error but don't fail the deletion
		log.Printf("Warning: Failed to cleanup files for function ID %d: %v", functionID, err)
	}

	return &DeletionResult{
		FunctionID: functionID,
		Deleted:    true,
	}, nil
}

// cleanupFiles removes all cached binary and JSON files for a function.
// Uses glob pattern to match all versions of the function's files.
func (ds *DeletionService) cleanupFiles(functionID int) error {
	// Pattern matches: /tmp/trezo-funk/<id>-* (binaries and JSON files)
	pattern := filepath.Join(funkCacheDir, fmt.Sprintf("%d-*", functionID))

	// Find all matching files
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("failed to glob files: %w", err)
	}

	// Delete all matching files
	for _, filePath := range matches {
		if err := os.Remove(filePath); err != nil {
			// Log individual file errors but continue with other files
			log.Printf("Warning: Failed to remove file %s: %v", filePath, err)
		}
	}

	return nil
}

