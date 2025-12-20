package admin

import (
	"context"
	"net/http"
	"time"

	"trezo-funk/internal/server/api/admin/shared"
	"trezo-funk/internal/server/service/processmanager"
)

// ProcessStart handles POST /api/process/{function-name}/start requests.
// It manually starts a process for a function, bypassing MAX_PROCESS_TRY limit.
func ProcessStart(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.HandleProcessOperation(w, r, func(ctx context.Context, functionName string) (interface{}, error) {
			return service.StartProcess(ctx, functionName)
		}, 30*time.Second)
	}
}

// ProcessStop handles POST /api/process/{function-name}/stop requests.
// It stops a running process for a function.
func ProcessStop(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.HandleProcessOperation(w, r, func(ctx context.Context, functionName string) (interface{}, error) {
			return service.StopProcess(ctx, functionName)
		}, 30*time.Second)
	}
}

// ProcessEnable handles POST /api/process/{function-name}/enable requests.
// It enables a disabled process.
func ProcessEnable(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.HandleProcessOperation(w, r, func(ctx context.Context, functionName string) (interface{}, error) {
			return service.EnableProcess(ctx, functionName)
		}, 10*time.Second)
	}
}

// ProcessDisable handles POST /api/process/{function-name}/disable requests.
// It disables a process so the scheduler ignores it.
func ProcessDisable(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.HandleProcessOperation(w, r, func(ctx context.Context, functionName string) (interface{}, error) {
			return service.DisableProcess(ctx, functionName)
		}, 10*time.Second)
	}
}

