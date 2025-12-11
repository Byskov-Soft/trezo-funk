package processmanager

import (
	"context"
	"fmt"

	"trezo-funk/internal/database"
)

// processResources contains binary and environment variables for a process.
type processResources struct {
	binary  []byte
	envVars map[string]string
}

// validateProcessCanStart checks if a process can be started.
// It validates that the process exists, is not running, and is not disabled.
func (s *ProcessManagementService) validateProcessCanStart(ctx context.Context, functionName string, metadata *database.FunctionMetadata) error {
	// Check if process is already running
	pid, err := s.db.GetProcessPID(ctx, metadata.ID)
	if err != nil {
		return &ProcessManagementError{
			Type:    "Database",
			Message: "failed to check process status",
			Err:     err,
		}
	}

	// Check if process is disabled
	enabled, err := s.db.GetProcessEnabled(ctx, metadata.ID)
	if err != nil {
		return &ProcessManagementError{
			Type:    "Database",
			Message: "failed to check process enabled status",
			Err:     err,
		}
	}
	if enabled != nil && !*enabled {
		return &ProcessManagementError{
			Type:    "InvalidOperation",
			Message: fmt.Sprintf("process for function '%s' is disabled and cannot be started", functionName),
		}
	}

	// Check if process is already running
	if pid != nil {
		return &ProcessManagementError{
			Type:    "InvalidOperation",
			Message: fmt.Sprintf("process for function '%s' is already running (PID: %d)", functionName, *pid),
		}
	}

	return nil
}

// getProcessResources retrieves binary and environment variables from the database.
func (s *ProcessManagementService) getProcessResources(ctx context.Context, functionID int) (*processResources, error) {
	binary, err := s.db.GetFunctionBinary(ctx, functionID)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to get function binary",
			Err:     err,
		}
	}

	envVars, err := s.db.GetFunctionEnvVars(ctx, functionID)
	if err != nil {
		return nil, &ProcessManagementError{
			Type:    "Database",
			Message: "failed to get function environment variables",
			Err:     err,
		}
	}

	return &processResources{
		binary:  binary,
		envVars: envVars,
	}, nil
}

// prepareEnvironmentVariables handles nil maps (metadata variables are already in env vars).
func prepareEnvironmentVariables(envVars map[string]string) map[string]string {
	if envVars == nil {
		envVars = make(map[string]string)
	}
	// Metadata variables (including META_TYPE) are already in env vars, no need to add anything
	return envVars
}

// ensureProcessEnabled sets the enabled flag to true if it's nil.
func (s *ProcessManagementService) ensureProcessEnabled(ctx context.Context, functionID int) error {
	enabled, err := s.db.GetProcessEnabled(ctx, functionID)
	if err != nil {
		return &ProcessManagementError{
			Type:    "Database",
			Message: "failed to check process enabled status",
			Err:     err,
		}
	}

	if enabled == nil {
		// Set enabled to true for new process
		if err := s.db.SetProcessEnabled(ctx, functionID, true); err != nil {
			return &ProcessManagementError{
				Type:    "Database",
				Message: "failed to set process enabled",
				Err:     err,
			}
		}
	}

	return nil
}

// getFunctionMetadata is a helper to get function metadata.
func (s *ProcessManagementService) getFunctionMetadata(ctx context.Context, functionName string) (*database.FunctionMetadata, error) {
	return s.db.GetFunctionMetadata(ctx, functionName)
}

// validateProcessExists checks if a function is a process by checking META_TYPE=process in environment variables.
func (s *ProcessManagementService) validateProcessExists(ctx context.Context, functionName string, metadata *database.FunctionMetadata) error {
	// Get environment variables to check META_TYPE
	envVars, err := s.db.GetFunctionEnvVars(ctx, metadata.ID)
	if err != nil {
		return &ProcessManagementError{
			Type:    "Database",
			Message: "failed to get function environment variables",
			Err:     err,
		}
	}

	// Check if META_TYPE=process
	metaType, exists := envVars["META_TYPE"]
	if !exists || metaType != "process" {
		// Function exists but is not a process
		return &ProcessManagementError{
			Type:    "InvalidOperation",
			Message: fmt.Sprintf("function '%s' is not a process (META_TYPE != process)", functionName),
		}
	}
	return nil
}
