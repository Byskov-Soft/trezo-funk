package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// GetFunctionMetadata retrieves function ID and updated_at timestamp by function name.
// Returns an error if the function is not found or if the database query fails.
func (db *DB) GetFunctionMetadata(ctx context.Context, name string) (*FunctionMetadata, error) {
	var metadata FunctionMetadata
	err := db.Pool.QueryRow(ctx,
		"SELECT id, updated_at FROM function WHERE name = $1",
		name).Scan(&metadata.ID, &metadata.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: %s", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query function metadata: %w", err)
	}
	return &metadata, nil
}

