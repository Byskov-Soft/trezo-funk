package user

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"trezo-funk/internal/config"

	"github.com/go-chi/chi/v5"
	"github.com/pashagolub/pgxmock/v3"
)

func TestUnitDownload_RequiresJWT(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	cfg := &config.Config{
		Auth: config.AuthConfig{DisableAuth: false},
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/1", nil)

	router := chi.NewRouter()
	router.Get("/api/download/{id}", Download(db, cfg, nil))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status code 503, got %d", w.Code)
	}
}

func TestUnitDownload_RejectsInvalidJWT(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	jwtMgr := createMockJWTManager()
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/1", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")

	router := chi.NewRouter()
	router.Get("/api/download/{id}", Download(db, cfg, jwtMgr))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401, got %d", w.Code)
	}
}

func TestUnitDownload_InvalidID(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	jwtMgr := createMockJWTManager()
	token, _ := jwtMgr.GenerateToken("user123", nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/abc", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	router := chi.NewRouter()
	router.Get("/api/download/{id}", Download(db, cfg, jwtMgr))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", w.Code)
	}
}

func TestUnitDownload_ServesOwnFile(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "user123_1_hello")
	content := []byte("download-me")
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	mock.ExpectQuery("SELECT id, tenant_id, description, file_path FROM user_file WHERE id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"id", "tenant_id", "description", "file_path"}).
			AddRow(1, "user123", "Hello", path))

	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	jwtMgr := createMockJWTManager()
	token, _ := jwtMgr.GenerateToken("user123", nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/1", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	router := chi.NewRouter()
	router.Get("/api/download/{id}", Download(db, cfg, jwtMgr))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	if w.Body.String() != string(content) {
		t.Errorf("Expected body %q, got %q", content, w.Body.String())
	}
}

func TestUnitDownload_OtherTenantReturns404(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	mock.ExpectQuery("SELECT id, tenant_id, description, file_path FROM user_file WHERE id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"id", "tenant_id", "description", "file_path"}).
			AddRow(1, "other", "Hello", "/files/x"))

	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	jwtMgr := createMockJWTManager()
	token, _ := jwtMgr.GenerateToken("user123", nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/1", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	router := chi.NewRouter()
	router.Get("/api/download/{id}", Download(db, cfg, jwtMgr))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", w.Code)
	}
}

func TestUnitDownloadList_FiltersByTenant(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	created := time.Date(2026, 9, 19, 12, 0, 0, 0, time.UTC)
	mock.ExpectQuery("SELECT id, created_at, tenant_id, description, file_path, size_bytes").
		WithArgs("user123").
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "tenant_id", "description", "file_path", "size_bytes"}).
			AddRow(3, created, "user123", "Report", "/files/user123_3_report", int64(2048)))

	cfg := &config.Config{
		Auth:   config.AuthConfig{DisableAuth: false},
		Server: config.ServerConfig{UserUploadMB: 10},
	}
	jwtMgr := createMockJWTManager()
	token, _ := jwtMgr.GenerateToken("user123", nil)

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/download/list", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	router := chi.NewRouter()
	router.Get("/api/download/list", DownloadList(db, cfg, jwtMgr))
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var got downloadListResponse
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if got.MaxKB != 10*1024 {
		t.Errorf("max_kb %d, want %d", got.MaxKB, 10*1024)
	}
	if got.UsedKB != 2 {
		t.Errorf("used_kb %d, want 2", got.UsedKB)
	}
	if len(got.Files) != 1 || got.Files[0].ID != 3 || got.Files[0].Filename != "user123_3_report" {
		t.Errorf("unexpected files: %+v", got.Files)
	}
	if got.Files[0].SizeKB != 2 {
		t.Errorf("size_kb %d, want 2", got.Files[0].SizeKB)
	}
	if !got.Files[0].CreatedAt.Equal(created) {
		t.Errorf("created_at %v, want %v", got.Files[0].CreatedAt, created)
	}
}
