package shared

import (
	"context"
	"net/http"
	"time"

	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

// CreateTimeoutContext creates a context with timeout from the request context.
// Returns the context and cancel function. The caller should defer cancel().
func CreateTimeoutContext(r *http.Request, timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), timeout)
}

// ExtractFunctionNameParam extracts the "function-name" URL parameter and validates it.
// Returns the function name and true if valid, or empty string and false if invalid.
// If invalid, an error response is written to w.
func ExtractFunctionNameParam(r *http.Request, w http.ResponseWriter) (string, bool) {
	functionName := chi.URLParam(r, "function-name")
	if functionName == "" {
		utils.RespondError(w, http.StatusBadRequest, "function name is required")
		return "", false
	}
	return functionName, true
}

// ExtractResourceNameParam extracts the "name" URL parameter and validates it.
// Returns the resource name and true if valid, or empty string and false if invalid.
// If invalid, an error response is written to w.
func ExtractResourceNameParam(r *http.Request, w http.ResponseWriter) (string, bool) {
	resourceName := chi.URLParam(r, "name")
	if resourceName == "" {
		utils.RespondError(w, http.StatusBadRequest, "resource name is required")
		return "", false
	}
	return resourceName, true
}

// ProcessOperationFunc is a function type for process management operations.
// It takes a context and function name, and returns a result and error.
type ProcessOperationFunc func(ctx context.Context, functionName string) (interface{}, error)

// HandleProcessOperation handles the common pattern for process management operations:
// 1. Extract function name from URL parameter
// 2. Validate function name
// 3. Create context with timeout
// 4. Call the service operation
// 5. Handle errors
// 6. Return success response
func HandleProcessOperation(
	w http.ResponseWriter,
	r *http.Request,
	operation ProcessOperationFunc,
	timeout time.Duration,
) {
	// Extract function name from URL path
	functionName, ok := ExtractFunctionNameParam(r, w)
	if !ok {
		return
	}

	// Create context with timeout
	ctx, cancel := CreateTimeoutContext(r, timeout)
	defer cancel()

	// Delegate to process management service
	result, err := operation(ctx, functionName)
	if err != nil {
		common.HandleProcessManagementError(w, err)
		return
	}

	// Return success response
	common.RespondJSON(w, http.StatusOK, result)
}

