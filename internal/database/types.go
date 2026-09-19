package database

import "time"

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

// FunctionMetadata represents function metadata retrieved by name.
// It contains the function ID and updated_at timestamp needed for binary caching.
type FunctionMetadata struct {
	ID        int       // Function ID
	UpdatedAt time.Time // Last update timestamp
}

// UserFile is a persisted tenant file tracked for download and quota.
type UserFile struct {
	ID          int
	CreatedAt   time.Time
	TenantID    string
	Description string
	FilePath    string
	SizeBytes   int64
}
