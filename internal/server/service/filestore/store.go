package filestore

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"

	"github.com/jackc/pgx/v5"
)

// StoredFile is the persist result returned to API handlers.
type StoredFile struct {
	ID          int
	Filename    string
	FilePath    string
	Description string
	TenantID    string
}

// Persister stores tenant files under quota.
type Persister interface {
	Persist(ctx context.Context, tenantID, description, shortName string, data []byte) (*StoredFile, error)
}

// Store persists files on disk and in user_file.
type Store struct {
	db  *database.DB
	cfg *config.Config
}

// New returns a Store.
func New(db *database.DB, cfg *config.Config) *Store {
	return &Store{db: db, cfg: cfg}
}

// Persist writes a tenant file, then evicts oldest files so usage is <= hard cap.
func (s *Store) Persist(
	ctx context.Context,
	tenantID, description, shortName string,
	data []byte,
) (*StoredFile, error) {
	if strings.TrimSpace(description) == "" {
		return nil, ErrDescriptionRequired
	}
	if err := ValidateShortName(shortName); err != nil {
		return nil, err
	}

	hardCap := s.cfg.UserFileHardCapBytes()
	if int64(len(data)) > hardCap {
		return nil, ErrQuotaExceeded
	}

	filesDir := s.cfg.ResolveFilesDir()
	if err := os.MkdirAll(filesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create files directory: %w", err)
	}

	var stored *StoredFile
	err := s.db.WithTenantFileLock(ctx, tenantID, func(tx pgx.Tx) error {
		id, err := database.InsertUserFile(
			ctx,
			tx,
			tenantID,
			description,
			"",
			int64(len(data)),
		)
		if err != nil {
			return err
		}

		filename := FileName(tenantID, id, shortName)
		filePath := filepath.Join(filesDir, filename)
		if err := os.WriteFile(filePath, data, 0644); err != nil {
			return fmt.Errorf("failed to write file: %w", err)
		}
		if err := database.UpdateUserFilePath(ctx, tx, id, filePath); err != nil {
			_ = os.Remove(filePath)
			return err
		}

		files, err := database.ListUserFilesByTenantTx(ctx, tx, tenantID)
		if err != nil {
			return err
		}

		sized := make([]sizedFile, 0, len(files))
		byID := make(map[int]database.UserFile, len(files))
		for _, f := range files {
			byID[f.ID] = f
			sized = append(sized, sizedFile{ID: f.ID, Size: f.SizeBytes})
		}

		for _, evictID := range SelectEvictions(sized, id, hardCap) {
			old := byID[evictID]
			if old.FilePath != "" {
				if err := os.Remove(old.FilePath); err != nil && !os.IsNotExist(err) {
					return fmt.Errorf("failed to delete old file: %w", err)
				}
			}
			if err := database.DeleteUserFileTx(ctx, tx, evictID); err != nil {
				return err
			}
		}

		stored = &StoredFile{
			ID:          id,
			Filename:    filename,
			FilePath:    filePath,
			Description: description,
			TenantID:    tenantID,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stored, nil
}
