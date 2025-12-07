package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// UpsertFunction inserts or updates a function and its environment variables atomically.
// If a function with the same name exists, it replaces the function binary, description,
// and all its environment variables. It also resets restart_count to 0 and clears pid
// to give the redeployed function a fresh start. If the function doesn't exist, a new record is created.
//
// All operations (function insert/update, environment variable delete/insert) are executed
// within a single database transaction to ensure consistency. If any operation fails,
// the entire transaction is rolled back.
//
// Parameters:
//   - ctx: Context for the database operation
//   - name: Function name (used to check for existing function)
//   - description: Function description
//   - binary: Function binary data (stored as BYTEA)
//   - envVars: Map of environment variable key-value pairs
//
// Returns:
//   - *FunctionResult: Function metadata including ID and timestamps
//   - error: Error if the operation fails
func (db *DB) UpsertFunction(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*FunctionResult, error) {
	// Begin transaction
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx) // Ignore rollback error if transaction was committed successfully
	}()

	var functionID int
	var createdAt, updatedAt time.Time
	var isUpdate bool

	// Check if function exists by name
	var existingID int
	err = tx.QueryRow(ctx, "SELECT id, created_at, updated_at FROM function WHERE name = $1", name).Scan(&existingID, &createdAt, &updatedAt)

	if err == pgx.ErrNoRows {
		// Function doesn't exist - insert new function
		err = tx.QueryRow(ctx,
			`INSERT INTO function (name, description, "binary", created_at, updated_at)
			 VALUES ($1, $2, $3, NOW(), NOW())
			 RETURNING id, created_at, updated_at`,
			name, description, binary).Scan(&functionID, &createdAt, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to insert function: %w", err)
		}
		isUpdate = false
	} else if err != nil {
		return nil, fmt.Errorf("failed to check for existing function: %w", err)
	} else {
		// Function exists - update it
		// Reset restart_count and clear pid on redeployment to give fresh start
		functionID = existingID
		err = tx.QueryRow(ctx,
			`UPDATE function 
			 SET description = $1, "binary" = $2, updated_at = NOW(), restart_count = 0, pid = NULL
			 WHERE id = $3
			 RETURNING created_at, updated_at`,
			description, binary, functionID).Scan(&createdAt, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to update function: %w", err)
		}

		// Delete all existing environment variables for this function
		_, err = tx.Exec(ctx, "DELETE FROM environment WHERE function_id = $1", functionID)
		if err != nil {
			return nil, fmt.Errorf("failed to delete existing environment variables: %w", err)
		}
		isUpdate = true
	}

	// Insert new environment variables
	if len(envVars) > 0 {
		for key, value := range envVars {
			_, err = tx.Exec(ctx,
				"INSERT INTO environment (function_id, key, value) VALUES ($1, $2, $3)",
				functionID, key, value)
			if err != nil {
				return nil, fmt.Errorf("failed to insert environment variable: %w", err)
			}
		}
	}

	// Commit transaction
	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &FunctionResult{
		ID:          functionID,
		Name:        name,
		Description: description,
		CreatedAt:   createdAt,
		UpdatedAt:   updatedAt,
		IsUpdate:    isUpdate,
	}, nil
}

