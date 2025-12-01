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
}

// UpdateProcessPID updates the PID for a function.
func (db *DB) UpdateProcessPID(ctx context.Context, functionID int, pid *int) error {
	_, err := db.Pool.Exec(ctx,
		"UPDATE function SET pid = $1 WHERE id = $2",
		pid, functionID)
	if err != nil {
		return fmt.Errorf("failed to update process PID: %w", err)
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

// GetAllProcessFunctions retrieves all functions with non-null PID.
func (db *DB) GetAllProcessFunctions(ctx context.Context) ([]ProcessFunction, error) {
	rows, err := db.Pool.Query(ctx,
		`SELECT f.id, f.name, f.pid, f.restart_count, f."binary"
		 FROM function f
		 WHERE f.pid IS NOT NULL`)
	if err != nil {
		return nil, fmt.Errorf("failed to query process functions: %w", err)
	}
	defer rows.Close()

	var functions []ProcessFunction
	for rows.Next() {
		var pf ProcessFunction
		var pid *int
		err := rows.Scan(&pf.ID, &pf.Name, &pid, &pf.RestartCount, &pf.Binary)
		if err != nil {
			return nil, fmt.Errorf("failed to scan process function: %w", err)
		}
		pf.PID = pid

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

