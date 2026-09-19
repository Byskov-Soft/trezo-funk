package user

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"trezo-funk/internal/config"
	"trezo-funk/internal/server/service/filestore"
	"trezo-funk/internal/server/service/internalkeymanager"
)

func TestUnitFiles_RequiresInternalKey(t *testing.T) {
	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	ikm := internalkeymanager.New()
	handler := Files(cfg, ikm, &stubPersister{})
	req := httptest.NewRequest("POST", "/api/files", nil)
	w := httptest.NewRecorder()
	handler(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", w.Code)
	}
}

func TestUnitFiles_RequiresTenantID(t *testing.T) {
	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	ikm := internalkeymanager.New()
	key, err := ikm.GetKey(1, "fn")
	if err != nil {
		t.Fatal(err)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("description", "d")
	_ = writer.WriteField("short_name", "n")
	fw, _ := writer.CreateFormFile("file", "f.txt")
	_, _ = fw.Write([]byte("x"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("INTERNAL_KEY", key)
	w := httptest.NewRecorder()
	Files(cfg, ikm, &stubPersister{file: &filestore.StoredFile{ID: 1, Filename: "t_1_n"}})(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestUnitFiles_PersistsAndReturnsID(t *testing.T) {
	cfg := &config.Config{Auth: config.AuthConfig{DisableAuth: false}}
	ikm := internalkeymanager.New()
	key, err := ikm.GetKey(1, "fn")
	if err != nil {
		t.Fatal(err)
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("tenant_id", "acme")
	_ = writer.WriteField("description", "Invoice")
	_ = writer.WriteField("short_name", "inv")
	fw, _ := writer.CreateFormFile("file", "f.txt")
	_, _ = fw.Write([]byte("x"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/files", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("INTERNAL_KEY", key)
	w := httptest.NewRecorder()
	Files(cfg, ikm, &stubPersister{file: &filestore.StoredFile{ID: 4, Filename: "acme_4_inv"}})(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Expected 200, got %d body=%s", w.Code, w.Body.String())
	}
	var resp persistResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.ID != 4 || resp.Filename != "acme_4_inv" {
		t.Errorf("unexpected response %+v", resp)
	}
}
