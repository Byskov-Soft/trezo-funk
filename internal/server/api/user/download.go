package user

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/common"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
)

type downloadListItem struct {
	ID          int       `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	Description string    `json:"description"`
	Filename    string    `json:"filename"`
	SizeKB      int64     `json:"size_kb"`
}

type downloadListResponse struct {
	MaxKB  int64              `json:"max_kb"`
	UsedKB int64              `json:"used_kb"`
	Files  []downloadListItem `json:"files"`
}

func bytesToKB(n int64) int64 {
	return n / 1024
}

// DownloadList returns stored files for the JWT tenant.
// GET /api/download/list
func DownloadList(db *database.DB, cfg *config.Config, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserJWT(w, r, cfg, jwtMgr, "DownloadList")
		if !ok {
			return
		}

		var (
			files []database.UserFile
			err   error
		)
		if userID == "" {
			files, err = db.ListAllUserFiles(r.Context())
		} else {
			files, err = db.ListUserFilesByTenant(r.Context(), userID)
		}
		if err != nil {
			log.Printf("Failed to list user files: %v", err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}

		var used int64
		items := make([]downloadListItem, 0, len(files))
		for _, f := range files {
			used += f.SizeBytes
			items = append(items, downloadListItem{
				ID:          f.ID,
				CreatedAt:   f.CreatedAt,
				Description: f.Description,
				Filename:    filepath.Base(f.FilePath),
				SizeKB:      bytesToKB(f.SizeBytes),
			})
		}
		common.RespondJSON(w, http.StatusOK, downloadListResponse{
			MaxKB:  int64(cfg.Server.UserUploadMB) * 1024,
			UsedKB: bytesToKB(used),
			Files:  items,
		})
	}
}

// Download serves a stored file by id for the JWT tenant.
// GET /api/download/{id}
func Download(db *database.DB, cfg *config.Config, jwtMgr *jwtmanager.JWTManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := requireUserJWT(w, r, cfg, jwtMgr, "Download")
		if !ok {
			return
		}

		id, err := strconv.Atoi(chi.URLParam(r, "id"))
		if err != nil || id < 1 {
			utils.RespondError(w, http.StatusBadRequest, "invalid id")
			return
		}

		row, err := db.GetUserFileByID(r.Context(), id)
		if err != nil {
			log.Printf("Failed to get user file %d: %v", id, err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if row == nil || (userID != "" && row.TenantID != userID) {
			utils.RespondError(w, http.StatusNotFound, "not found")
			return
		}

		info, err := os.Stat(row.FilePath)
		if err != nil {
			if os.IsNotExist(err) {
				utils.RespondError(w, http.StatusNotFound, "not found")
				return
			}
			log.Printf("Failed to stat download file %s: %v", row.FilePath, err)
			utils.RespondError(w, http.StatusInternalServerError, "internal server error")
			return
		}
		if !info.Mode().IsRegular() {
			utils.RespondError(w, http.StatusNotFound, "not found")
			return
		}

		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filepath.Base(row.FilePath)))
		http.ServeFile(w, r, row.FilePath)
	}
}
