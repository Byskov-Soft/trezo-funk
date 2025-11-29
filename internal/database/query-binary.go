package database

import (
	"context"
	"fmt"


	"github.com/jackc/pgx/v5"
)

// GetFunctionBinary retrieves the binary data for a function by its ID.
// Returns the binary data as a byte slice, or an error if the function is not found or query fails.
func (db *DB) GetFunctionBinary(ctx context.Context, id int) ([]byte, error) {
	var binaryData []byte
	err := db.Pool.QueryRow(ctx,
		`SELECT "binary" FROM function WHERE id = $1`,
		id).Scan(&binaryData)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("function not found: id=%d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query function binary: %w", err)
	}
	return binaryData, nil
}

