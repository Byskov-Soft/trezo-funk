package admin

import (
	"log"
	"net/http"
	"time"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/admin/shared"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/service/deployer"
)

// DeployResponse represents the response structure for a successful deployment.
// It includes the function ID, metadata, timestamps, and whether this was an update or new deployment.
type DeployResponse struct {
	ID          int       `json:"id"`          // Function ID
	Name        string    `json:"name"`        // Function name
	Description string    `json:"description"` // Function description
	CreatedAt   time.Time `json:"created_at"`  // Creation timestamp
	UpdatedAt   time.Time `json:"updated_at"`  // Last update timestamp
	IsUpdate    bool      `json:"is_update"`   // True if this was an update to an existing function
}

// Deploy handles POST /api/deploy requests for uploading function binaries and environment variables.
// It accepts multipart/form-data with the following fields:
//   - "name": function name (required, validated)
//   - "description": optional function description
//   - "file": binary file (required, non-empty)
//   - "env": JSON object with environment variables (optional)
//
// The endpoint supports upsert behavior: if a function with the same name exists,
// it will be replaced with the new binary and environment variables.
// Request body size is limited to 100 MB.
func Deploy(db *database.DB, processManager deployer.ProcessManager, processRunner deployer.ProcessRunner) http.HandlerFunc {
	service := deployer.New(db)
	if processManager != nil && processRunner != nil {
		service.SetProcessRunner(processManager, processRunner)
		log.Printf("Deploy handler created with process services: processManager=%v, processRunner=%v", true, true)
	} else {
		log.Printf("Deploy handler created WITHOUT process services: processManager=%v, processRunner=%v", processManager != nil, processRunner != nil)
	}

	return func(w http.ResponseWriter, r *http.Request) {
		// Create context with timeout
		ctx, cancel := shared.CreateTimeoutContext(r, 30*time.Second)
		defer cancel()

		// Delegate to deployment service
		result, deployErr := service.Deploy(ctx, r)
		if deployErr != nil {
			common.HandleDeploymentError(w, deployErr)
			return
		}

		// Format and send success response
		response := DeployResponse{
			ID:          result.ID,
			Name:        result.Name,
			Description: result.Description,
			CreatedAt:   result.CreatedAt,
			UpdatedAt:   result.UpdatedAt,
			IsUpdate:    result.IsUpdate,
		}

		statusCode := http.StatusCreated
		if result.IsUpdate {
			statusCode = http.StatusOK
		}

		common.RespondJSON(w, statusCode, response)
	}
}

