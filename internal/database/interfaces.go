package database

import "context"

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

// FunctionDeleter defines the interface for deleting functions.
// It is used by DeletionService to enable unit testing with mocks.
type FunctionDeleter interface {
	DeleteFunction(ctx context.Context, name string) (int, error)
}

// FunctionRepository combines all function retrieval interfaces.
// It is used by FunctionRunner to access all function-related data.
type FunctionRepository interface {
	FunctionMetadataGetter
	FunctionBinaryGetter
	FunctionEnvVarsGetter
}

