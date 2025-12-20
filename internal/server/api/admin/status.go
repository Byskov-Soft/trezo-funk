package admin

import (
	"net/http"
	"time"

	"trezo-funk/internal/server/api/admin/shared"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/service/processmanager"
)

// StatusResponse represents the response structure for the status endpoint.
type StatusResponse struct {
	Functions []FunctionStatus `json:"functions"`
}

// FunctionStatus represents the status of a function.
type FunctionStatus struct {
	Name         string         `json:"name"`
	IsProcess    bool           `json:"is_process"`
	ProcessStatus *ProcessStatusInfo `json:"process_status,omitempty"`
}

// ProcessStatusInfo represents the process status information.
type ProcessStatusInfo struct {
	Enabled      bool `json:"enabled"`
	RestartCount int  `json:"restart_count"`
	Running      bool `json:"running"`
}

// Status handles GET /api/status requests.
// It returns an overview of all deployed functions and their process status.
func Status(service processmanager.ProcessManagementServiceInterface) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create context with timeout
		ctx, cancel := shared.CreateTimeoutContext(r, 10*time.Second)
		defer cancel()

		// Get overview from service
		overview, err := service.GetProcessOverview(ctx)
		if err != nil {
			common.HandleProcessManagementError(w, err)
			return
		}

		// Convert to response format
		functions := make([]FunctionStatus, len(overview))
		for i, fo := range overview {
			fs := FunctionStatus{
				Name:      fo.Name,
				IsProcess: fo.IsProcess,
			}
			if fo.ProcessStatus != nil {
				fs.ProcessStatus = &ProcessStatusInfo{
					Enabled:      fo.ProcessStatus.Enabled,
					RestartCount: fo.ProcessStatus.RestartCount,
					Running:      fo.ProcessStatus.Running,
				}
			}
			functions[i] = fs
		}

		response := StatusResponse{
			Functions: functions,
		}

		// Return success response
		common.RespondJSON(w, http.StatusOK, response)
	}
}

