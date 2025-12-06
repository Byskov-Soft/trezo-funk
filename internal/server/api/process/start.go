package process

import (
	"context"
	"net/http"
	"time"

	"trezo-funk/internal/server/api"
	"trezo-funk/internal/server/service/processmanager"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

// ProcessStart handles POST /api/process/{function-name}/start requests.
// It manually starts a process for a function, bypassing MAX_PROCESS_TRY limit.
func ProcessStart(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Extract function name from URL path
		functionName := chi.URLParam(r, "function-name")
		if functionName == "" {
			utils.RespondError(w, http.StatusBadRequest, "function name is required")
			return
		}

		// Create context with timeout
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		// Delegate to process management service
		result, err := service.StartProcess(ctx, functionName)
		if err != nil {
			api.HandleProcessManagementError(w, err)
			return
		}

		// Return success response
		api.RespondJSON(w, http.StatusOK, result)
	}
}

