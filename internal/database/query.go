package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// FunctionUpserter defines the interface for upserting functions.
// It is used by DeploymentService to enable unit testing with mocks.
type FunctionUpserter interface {
	UpsertFunction(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*FunctionResult, error)
}

// FunctionMetadataGetter defines the interface for retrieving function metadata.
// It is used by FunctionRunner to enable unit testing with mocks.
type FunctionMetadataGetter interface {
	GetFunctionMetadata(ctx context.Context, name string) (*FunctionMetadata, error)
}

// FunctionBinaryGetter defines the interface for retrieving function binaries.
// It is used by FunctionRunner to enable unit testing with mocks.
type FunctionBinaryGetter interface {
	GetFunctionBinary(ctx context.Context, id int) ([]byte, error)
}

// FunctionEnvVarsGetter defines the interface for retrieving function environment variables.
// It is used by FunctionRunner to enable unit testing with mocks.
type FunctionEnvVarsGetter interface {
	GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error)
}

// FunctionRepository combines all function retrieval interfaces.
// It is used by FunctionRunner to access all function-related data.
type FunctionRepository interface {
	FunctionMetadataGetter
	FunctionBinaryGetter
	FunctionEnvVarsGetter
}

// FunctionResult represents a function record returned from the database.
// It contains the function ID, name, description, timestamps, and whether this was an update operation.
type FunctionResult struct {
	ID          int       // Function ID (primary key)
	Name        string    // Function name
	Description string    // Function description
	CreatedAt   time.Time // Creation timestamp
	UpdatedAt   time.Time // Last update timestamp
	IsUpdate    bool      // True if this was an update to an existing function
}

// UpsertFunction inserts or updates a function and its environment variables atomically.
// If a function with the same name exists, it replaces the function binary, description,
// and all its environment variables. If the function doesn't exist, a new record is created.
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
	defer tx.Rollback(ctx)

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
		functionID = existingID
		err = tx.QueryRow(ctx,
			`UPDATE function 
			 SET description = $1, "binary" = $2, updated_at = NOW()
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

// FunctionMetadata represents function metadata retrieved by name.
// It contains the function ID and updated_at timestamp needed for binary caching.
type FunctionMetadata struct {
	ID        int       // Function ID
	UpdatedAt time.Time // Last update timestamp
}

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

