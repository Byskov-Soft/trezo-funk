package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ProcessFunction represents a function with a running process.
type ProcessFunction struct {
	ID           int
	Name         string
	PID          *int
	RestartCount int
	Binary       []byte
	EnvVars      map[string]string
	Enabled      *bool
}

// UpdateProcessPID updates the PID for a function.
func (db *DB) UpdateProcessPID(ctx context.Context, functionID int, pid *int) error {
	tag, err := db.Pool.Exec(ctx,
		"UPDATE function SET pid = $1 WHERE id = $2",
		pid, functionID)
	if err != nil {
		return fmt.Errorf("failed to update process PID: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("function not found: id=%d", functionID)
	}
	return nil
}

// GetProcessPID retrieves the PID for a function.
func (db *DB) GetProcessPID(ctx context.Context, functionID int) (*int, error) {
	var pid *int
	err := db.Pool.QueryRow(ctx,
		"SELECT pid FROM function WHERE id = $1",
		functionID).Scan(&pid)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: id=%d", functionID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query process PID: %w", err)
	}
	return pid, nil
}

// IncrementRestartCount increments the restart_count for a function.
func (db *DB) IncrementRestartCount(ctx context.Context, functionID int) error {
	_, err := db.Pool.Exec(ctx,
		"UPDATE function SET restart_count = restart_count + 1 WHERE id = $1",
		functionID)
	if err != nil {
		return fmt.Errorf("failed to increment restart count: %w", err)
	}
	return nil
}

// ResetRestartCount resets the restart_count to 0 for a function.
func (db *DB) ResetRestartCount(ctx context.Context, functionID int) error {
	_, err := db.Pool.Exec(ctx,
		"UPDATE function SET restart_count = 0 WHERE id = $1",
		functionID)
	if err != nil {
		return fmt.Errorf("failed to reset restart count: %w", err)
	}
	return nil
}

// GetAllProcessFunctions retrieves all enabled process functions (running or stopped).
// A function is a process if it has META_TYPE=process in its environment variables.
// Returns processes where enabled IS NULL OR enabled = true (excludes disabled processes).
// Includes both running processes (has PID) and stopped processes (no PID) that are enabled.
func (db *DB) GetAllProcessFunctions(ctx context.Context) ([]ProcessFunction, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT f.id, f.name, f.pid, f.restart_count, f."binary", f.enabled
		 FROM function f
		 INNER JOIN environment e ON e.function_id = f.id
		 WHERE e.key = 'META_TYPE' AND e.value = 'process'
		   AND (f.enabled IS NULL OR f.enabled = true)`)
	if err != nil {
		return nil, fmt.Errorf("failed to query process functions: %w", err)
	}
	defer rows.Close()

	var functions []ProcessFunction
	for rows.Next() {
		var pf ProcessFunction
		var pid *int
		var enabled *bool
		err := rows.Scan(&pf.ID, &pf.Name, &pid, &pf.RestartCount, &pf.Binary, &enabled)
		if err != nil {
			return nil, fmt.Errorf("failed to scan process function: %w", err)
		}
		pf.PID = pid
		pf.Enabled = enabled

		// Get environment variables for this function
		envVars, err := db.GetFunctionEnvVars(ctx, pf.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get environment variables for function %d: %w", pf.ID, err)
		}
		pf.EnvVars = envVars

		functions = append(functions, pf)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating process functions: %w", err)
	}

	return functions, nil
}

// ClearProcessPID clears the PID and resets restart_count for a function.
func (db *DB) ClearProcessPID(ctx context.Context, functionID int) error {
	_, err := db.Pool.Exec(ctx,
		"UPDATE function SET pid = NULL, restart_count = 0 WHERE id = $1",
		functionID)
	if err != nil {
		return fmt.Errorf("failed to clear process PID: %w", err)
	}
	return nil
}

// SetProcessEnabled sets the enabled flag for a function.
func (db *DB) SetProcessEnabled(ctx context.Context, functionID int, enabled bool) error {
	_, err := db.Pool.Exec(ctx,
		"UPDATE function SET enabled = $1 WHERE id = $2",
		enabled, functionID)
	if err != nil {
		return fmt.Errorf("failed to set process enabled: %w", err)
	}
	return nil
}

// GetProcessEnabled retrieves the enabled state for a function.
// Returns nil if function not found, true/false if enabled is set, or nil if enabled is NULL (which means enabled).
func (db *DB) GetProcessEnabled(ctx context.Context, functionID int) (*bool, error) {
	var enabled *bool
	err := db.Pool.QueryRow(ctx,
		"SELECT enabled FROM function WHERE id = $1",
		functionID).Scan(&enabled)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: id=%d", functionID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query process enabled: %w", err)
	}
	return enabled, nil
}

// FunctionOverview represents a function with its process status for the overview endpoint.
type FunctionOverview struct {
	Name          string
	IsProcess     bool
	ProcessStatus *ProcessStatus
}

// ProcessStatus represents the process status information.
type ProcessStatus struct {
	Enabled      bool
	RestartCount int
	Running      bool
}

// GetAllFunctions retrieves all functions with their process status for the overview endpoint.
func (db *DB) GetAllFunctions(ctx context.Context) ([]FunctionOverview, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT f.id, f.name, f.pid, f.enabled, f.restart_count
		 FROM function f
		 ORDER BY f.name`)
	if err != nil {
		return nil, fmt.Errorf("failed to query functions: %w", err)
	}
	defer rows.Close()

	var functions []FunctionOverview
	for rows.Next() {
		var functionID int
		var name string
		var pid *int
		var enabled *bool
		var restartCount int
		err := rows.Scan(&functionID, &name, &pid, &enabled, &restartCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan function: %w", err)
		}

		fo := FunctionOverview{
			Name: name,
		}

		// Get environment variables to check META_TYPE
		envVars, err := db.GetFunctionEnvVars(ctx, functionID)
		if err != nil {
			return nil, fmt.Errorf("failed to get environment variables for function %d: %w", functionID, err)
		}

		// Determine if this is a process by checking META_TYPE=process
		metaType, exists := envVars["META_TYPE"]
		isProcess := exists && metaType == "process"
		fo.IsProcess = isProcess

		if isProcess {
			// Check if process is running
			running := pid != nil
			// enabled is true if NULL or true
			enabledValue := enabled == nil || *enabled
			fo.ProcessStatus = &ProcessStatus{
				Enabled:      enabledValue,
				RestartCount: restartCount,
				Running:      running,
			}
		}

		functions = append(functions, fo)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating functions: %w", err)
	}

	return functions, nil
}
