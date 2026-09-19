package user

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/filestore"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"
	"trezo-funk/internal/utils"
)

type persistResponse struct {
	ID       int    `json:"id"`
	Filename string `json:"filename"`
	Status   string `json:"status,omitempty"`
	Result   any    `json:"result,omitempty"`
}

// Upload handles file uploads, persists them, and executes handler functions.
// POST /api/upload
func Upload(
	db *database.DB,
	cfg *config.Config,
	ikm *internalkeymanager.InternalKeyManager,
	jwtMgr *jwtmanager.JWTManager,
	persister filestore.Persister,
) http.HandlerFunc {
	functionRunner := runner.NewFunctionRunner(db, cfg, ikm)

	return func(w http.ResponseWriter, r *http.Request) {
		shared.LimitRequestSize(r, shared.MaxRequestSize)

		userID, ok := requireUserJWT(w, r, cfg, jwtMgr, "Upload")
		if !ok {
			return
		}

		if err := r.ParseMultipartForm(shared.MaxRequestSize); err != nil {
			log.Printf("Failed to parse multipart form: %v", err)
			utils.RespondError(w, http.StatusBadRequest, "failed to parse multipart form")
			return
		}

		handlerName := r.FormValue("handler")
		if handlerName == "" {
			utils.RespondError(w, http.StatusBadRequest, "handler field is required")
			return
		}

		ctx := r.Context()
		metadata, err := db.GetFunctionMetadata(ctx, handlerName)
		if err != nil {
			if err.Error() == "function not found: "+handlerName {
				utils.RespondError(w, http.StatusBadRequest, "handler function not found: "+handlerName)
				return
			}
			log.Printf("Failed to retrieve function metadata: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		envVars, err := db.GetFunctionEnvVars(ctx, metadata.ID)
		if err != nil {
			log.Printf("Failed to retrieve function environment variables: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		funcData := &shared.FunctionMetadataAndEnvVars{
			Metadata: metadata,
			EnvVars:  envVars,
		}

		metaType, exists := funcData.EnvVars["META_TYPE"]
		if !exists || metaType != "upload-handler" {
			utils.RespondError(w, http.StatusBadRequest, fmt.Sprintf("handler function '%s' must have META_TYPE=upload-handler", handlerName))
			return
		}

		runMethod := funcData.EnvVars["META_RUN_METHOD"]
		if runMethod == "" {
			runMethod = "sync"
		}
		if runMethod != "sync" && runMethod != "async" {
			utils.RespondError(w, http.StatusBadRequest, "META_RUN_METHOD must be 'sync' or 'async'")
			return
		}

		if shared.CheckBounce(w, funcData.EnvVars) {
			return
		}

		stored, ok := persistUploadedFile(w, r, persister, userID)
		if !ok {
			return
		}

		extraEnv := map[string]string{
			"SRV_FILE_ID":   strconv.Itoa(stored.ID),
			"SRV_FILE_NAME": stored.Filename,
		}

		if runMethod == "async" {
			go func() {
				_, err := functionRunner.RunWithFilePath(
					context.Background(),
					handlerName,
					stored.FilePath,
					userID,
					extraEnv,
				)
				shared.UpdateBounce(funcData.EnvVars)
				if err != nil {
					log.Printf("Async handler execution failed for '%s': %v", handlerName, err)
				}
			}()

			common.RespondJSON(w, http.StatusOK, persistResponse{
				ID:       stored.ID,
				Filename: stored.Filename,
				Status:   "success",
			})
			return
		}

		result, err := functionRunner.RunWithFilePath(ctx, handlerName, stored.FilePath, userID, extraEnv)
		shared.UpdateBounce(funcData.EnvVars)
		if err != nil {
			shared.HandleExecutionError(w, err, handlerName)
			return
		}

		var handlerJSON any
		if err := json.Unmarshal([]byte(result.Output), &handlerJSON); err != nil {
			log.Printf("Handler output is not JSON: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "handler output is not valid JSON")
			return
		}

		common.RespondJSON(w, http.StatusOK, persistResponse{
			ID:       stored.ID,
			Filename: stored.Filename,
			Result:   handlerJSON,
		})
	}
}

func persistUploadedFile(
	w http.ResponseWriter,
	r *http.Request,
	persister filestore.Persister,
	tenantID string,
) (*filestore.StoredFile, bool) {
	description := strings.TrimSpace(r.FormValue("description"))
	shortName := r.FormValue("short_name")

	file, _, err := r.FormFile("file")
	if err != nil {
		log.Printf("Failed to get file from form: %v", err)
		utils.RespondError(w, http.StatusBadRequest, "file field is required")
		return nil, false
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Failed to read uploaded file: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "failed to save file")
		return nil, false
	}

	if persister == nil {
		log.Printf("File persister is not configured")
		utils.RespondError(w, http.StatusInternalServerError, "internal server error")
		return nil, false
	}

	stored, err := persister.Persist(r.Context(), tenantID, description, shortName, data)
	if err != nil {
		writePersistError(w, err)
		return nil, false
	}
	return stored, true
}

func writePersistError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, filestore.ErrQuotaExceeded):
		utils.RespondError(w, http.StatusRequestEntityTooLarge, "file exceeds storage quota")
	case errors.Is(err, filestore.ErrInvalidShortName):
		utils.RespondError(w, http.StatusBadRequest, "short_name is required and may only contain letters, digits, '_' and '-'")
	case errors.Is(err, filestore.ErrDescriptionRequired):
		utils.RespondError(w, http.StatusBadRequest, "description is required")
	case errors.Is(err, filestore.ErrTenantRequired):
		utils.RespondError(w, http.StatusBadRequest, "tenant_id is required")
	default:
		log.Printf("Failed to persist file: %v", err)
		utils.RespondError(w, http.StatusInternalServerError, "failed to save file")
	}
}
