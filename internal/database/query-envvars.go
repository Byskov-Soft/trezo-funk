package database

import (
	"context"
	"fmt"

)

// GetFunctionEnvVars retrieves all environment variables for a function by its ID.
// Returns a map of environment variable key-value pairs, or an error if the query fails.
func (db *DB) GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error) {
	rows, err := db.Pool.Query(ctx,
		"SELECT key, value FROM environment WHERE function_id = $1",
		id)
	if err != nil {
		return nil, fmt.Errorf("failed to query environment variables: %w", err)
	}
	defer rows.Close()

	envVars := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("failed to scan environment variable: %w", err)
		}
		envVars[key] = value
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating environment variables: %w", err)
	}

	return envVars, nil
}

