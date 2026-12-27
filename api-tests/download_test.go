package apitests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func getUploadHandlerBinary(t *testing.T) []byte {
	t.Helper()
	binaryPath := filepath.Join("testdata", "upload-handler")
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatalf("Failed to read upload handler binary: %v", err)
	}
	return binary
}

func TestFilePersistListDownload_API(t *testing.T) {
	serverURL := getServerURL()
	waitForServerReady(t, serverURL, 30*time.Second)

	db := setupTestDB(t)
	defer db.Close()

	handlerName := fmt.Sprintf("api-upload-handler-%d", time.Now().UnixNano())
	envJSON := addMetaTypeToEnvJSON(t, `{"META_RUN_METHOD":"sync"}`, "upload-handler")
	deployReq := createMultipartFormRequest(
		t,
		fmt.Sprintf("%s/api/deploy", serverURL),
		handlerName,
		"API upload handler",
		envJSON,
		getUploadHandlerBinary(t),
	)
	client := &http.Client{Timeout: 30 * time.Second}
	deployResp, err := client.Do(deployReq)
	if err != nil {
		t.Fatalf("deploy: %v", err)
	}
	body, _ := io.ReadAll(deployResp.Body)
	deployResp.Body.Close()
	if deployResp.StatusCode != http.StatusCreated && deployResp.StatusCode != http.StatusOK {
		t.Fatalf("deploy status %d: %s", deployResp.StatusCode, body)
	}
	defer func() {
		_, _ = db.Pool.Exec(context.Background(), `DELETE FROM function WHERE name = $1`, handlerName)
	}()

	content := fmt.Sprintf("api-file-%d-%s", time.Now().UnixNano(), string(make([]byte, 2048)))
	uploadBody := &bytes.Buffer{}
	writer := multipart.NewWriter(uploadBody)
	_ = writer.WriteField("handler", handlerName)
	_ = writer.WriteField("description", "API stored file")
	_ = writer.WriteField("short_name", "apifile")
	fw, err := writer.CreateFormFile("file", "payload.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte(content))
	writer.Close()

	uploadReq, err := http.NewRequest("POST", serverURL+"/api/upload", uploadBody)
	if err != nil {
		t.Fatal(err)
	}
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())
	addJWTHeader(uploadReq, getJWTToken(t))

	uploadResp, err := client.Do(uploadReq)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	uploadBytes, _ := io.ReadAll(uploadResp.Body)
	uploadResp.Body.Close()
	if uploadResp.StatusCode != http.StatusOK {
		t.Fatalf("upload status %d: %s", uploadResp.StatusCode, uploadBytes)
	}

	var uploaded struct {
		ID       int    `json:"id"`
		Filename string `json:"filename"`
		Result   any    `json:"result"`
	}
	if err := json.Unmarshal(uploadBytes, &uploaded); err != nil {
		t.Fatalf("parse upload: %v body=%s", err, uploadBytes)
	}
	if uploaded.ID < 1 {
		t.Fatalf("expected file id, got %+v", uploaded)
	}
	defer func() {
		_, _ = db.Pool.Exec(context.Background(), `DELETE FROM user_file WHERE id = $1`, uploaded.ID)
	}()

	listReq, err := http.NewRequest("GET", serverURL+"/api/download/list", nil)
	if err != nil {
		t.Fatal(err)
	}
	addJWTHeader(listReq, getJWTToken(t))
	listResp, err := client.Do(listReq)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	listBytes, _ := io.ReadAll(listResp.Body)
	listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("list status %d: %s", listResp.StatusCode, listBytes)
	}
	var listed struct {
		MaxKB  int64 `json:"max_kb"`
		UsedKB int64 `json:"used_kb"`
		Files  []struct {
			ID          int       `json:"id"`
			CreatedAt   time.Time `json:"created_at"`
			Description string    `json:"description"`
			Filename    string    `json:"filename"`
			SizeKB      int64     `json:"size_kb"`
		} `json:"files"`
	}
	if err := json.Unmarshal(listBytes, &listed); err != nil {
		t.Fatalf("parse list: %v", err)
	}
	if listed.MaxKB < 1 {
		t.Fatalf("expected max_kb: %s", listBytes)
	}
	found := false
	for _, item := range listed.Files {
		if item.ID == uploaded.ID && item.Description == "API stored file" {
			if item.CreatedAt.IsZero() {
				t.Fatalf("expected created_at on list item: %s", listBytes)
			}
			if item.SizeKB < 2 {
				t.Fatalf("expected size_kb >= 2, got %d: %s", item.SizeKB, listBytes)
			}
			if listed.UsedKB < item.SizeKB {
				t.Fatalf("used_kb %d < size_kb %d: %s", listed.UsedKB, item.SizeKB, listBytes)
			}
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("uploaded file not in list: %s", listBytes)
	}

	dlReq, err := http.NewRequest("GET", fmt.Sprintf("%s/api/download/%d", serverURL, uploaded.ID), nil)
	if err != nil {
		t.Fatal(err)
	}
	addJWTHeader(dlReq, getJWTToken(t))
	dlResp, err := client.Do(dlReq)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	dlBytes, _ := io.ReadAll(dlResp.Body)
	dlResp.Body.Close()
	if dlResp.StatusCode != http.StatusOK {
		t.Fatalf("download status %d: %s", dlResp.StatusCode, dlBytes)
	}
	if string(dlBytes) != content {
		t.Errorf("expected body %q, got %q", content, dlBytes)
	}
}

func TestFileDownload_OtherTenantReturns404_API(t *testing.T) {
	serverURL := getServerURL()
	waitForServerReady(t, serverURL, 30*time.Second)

	db := setupTestDB(t)
	defer db.Close()

	filename := fmt.Sprintf("other_1_secret-%d", time.Now().UnixNano())
	content := "not-yours"
	if _, stderr, err := execInContainer(t, "mkdir", "-p", "/files"); err != nil {
		t.Fatalf("mkdir: %v stderr=%s", err, stderr)
	}
	if _, stderr, err := execInContainer(t, "sh", "-c", fmt.Sprintf("printf '%s' > /files/%s", content, filename)); err != nil {
		t.Fatalf("write: %v stderr=%s", err, stderr)
	}
	defer func() {
		_, _, _ = execInContainer(t, "rm", "-f", "/files/"+filename)
	}()

	var id int
	err := db.Pool.QueryRow(
		context.Background(),
		`INSERT INTO user_file (tenant_id, description, file_path) VALUES ($1, $2, $3) RETURNING id`,
		"other-tenant",
		"secret",
		"/files/"+filename,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	defer func() {
		_, _ = db.Pool.Exec(context.Background(), `DELETE FROM user_file WHERE id = $1`, id)
	}()

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/download/%d", serverURL, id), nil)
	if err != nil {
		t.Fatal(err)
	}
	addJWTHeader(req, getJWTToken(t))
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 404, got %d: %s", resp.StatusCode, body)
	}
}

func TestFileDownload_MissingID_API(t *testing.T) {
	serverURL := getServerURL()
	waitForServerReady(t, serverURL, 30*time.Second)

	req, err := http.NewRequest("GET", fmt.Sprintf("%s/api/download/%d", serverURL, time.Now().UnixNano()), nil)
	if err != nil {
		t.Fatal(err)
	}
	addJWTHeader(req, getJWTToken(t))
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 404, got %d: %s", resp.StatusCode, body)
	}
}
