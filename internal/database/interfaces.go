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

// ProcessManager defines the interface for managing process-related database operations.
// It is used by ProcessRunner and ProcessScheduler to enable unit testing with mocks.
type ProcessManager interface {
	UpdateProcessPID(ctx context.Context, functionID int, pid *int) error
	GetProcessPID(ctx context.Context, functionID int) (*int, error)
	IncrementRestartCount(ctx context.Context, functionID int) error
	ResetRestartCount(ctx context.Context, functionID int) error
	GetAllProcessFunctions(ctx context.Context) ([]ProcessFunction, error)
	ClearProcessPID(ctx context.Context, functionID int) error
	GetFunctionBinary(ctx context.Context, id int) ([]byte, error)
	GetFunctionEnvVars(ctx context.Context, id int) (map[string]string, error)
	SetProcessEnabled(ctx context.Context, functionID int, enabled bool) error
	GetProcessEnabled(ctx context.Context, functionID int) (*bool, error)
	GetAllFunctions(ctx context.Context) ([]FunctionOverview, error)
	GetFunctionMetadata(ctx context.Context, name string) (*FunctionMetadata, error)
	ListUserFilePaths(ctx context.Context) ([]string, error)
}
