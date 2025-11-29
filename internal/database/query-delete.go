package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// DeleteFunction deletes a function by name and returns its ID for filesystem cleanup.
// If the function doesn't exist, returns 0 without error (idempotent behavior).
// Environment variables are automatically deleted via CASCADE constraint.
//
// Parameters:
//   - ctx: Context for the database operation
//   - name: Function name to delete
//
// Returns:
//   - int: Function ID (0 if function doesn't exist)
//   - error: Error if the operation fails
func (db *DB) DeleteFunction(ctx context.Context, name string) (int, error) {
	var functionID int
	err := db.Pool.QueryRow(ctx,
		"DELETE FROM function WHERE name = $1 RETURNING id",
		name).Scan(&functionID)

	if err == pgx.ErrNoRows {
		// Function doesn't exist - return 0 without error (idempotent)
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("failed to delete function: %w", err)
	}

	return functionID, nil
}

