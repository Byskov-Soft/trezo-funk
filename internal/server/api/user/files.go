package user

import (
	"log"
	"net/http"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/filestore"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/utils"
)

// Files persists a file from a function-to-function call.
// POST /api/files
func Files(
	cfg *config.Config,
	ikm *internalkeymanager.InternalKeyManager,
	persister filestore.Persister,
) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shared.LimitRequestSize(r, shared.MaxRequestSize)

		if !requireInternalKey(w, r, cfg, ikm, "Files") {
			return
		}

		if err := r.ParseMultipartForm(shared.MaxRequestSize); err != nil {
			log.Printf("Failed to parse multipart form: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "failed to parse multipart form")
			return
		}

		tenantID := strings.TrimSpace(r.FormValue("tenant_id"))
		if tenantID == "" {
			utils.RespondError(w, http.StatusBadRequest, "tenant_id is required")
			return
		}

		stored, ok := persistUploadedFile(w, r, persister, tenantID)
		if !ok {
			return
		}

		common.RespondJSON(w, http.StatusOK, persistResponse{
			ID:       stored.ID,
			Filename: stored.Filename,
		})
	}
}
