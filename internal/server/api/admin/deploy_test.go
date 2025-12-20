// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - File operations: Real (multipart form file handling)

package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"trezo-funk/internal/database"
	"trezo-funk/internal/utils"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"
)

// createMockDB creates a *database.DB with a mock pool for testing
func createMockDB(t *testing.T) (pgxmock.PgxPoolIface, *database.DB) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	db := &database.DB{Pool: mock}
	return mock, db
}

// createTestDeployRequest creates a multipart form request for testing
func createTestDeployRequest(name, description, envJSON string, fileContent []byte) *http.Request {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	
	if name != "" {
		_ = writer.WriteField("name", name)
	}
	if description != "" {
		_ = writer.WriteField("description", description)
	}
	if envJSON != "" {
		_ = writer.WriteField("env", envJSON)
	}
	if fileContent != nil {
		fileWriter, _ := writer.CreateFormFile("file", "test.bin")
		_, _ = fileWriter.Write(fileContent)
	}
	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestUnitDeploy_Returns201CreatedForNewFunction(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	createdAt := time.Now()
	updatedAt := time.Now()

	// Set up mock expectations for new function insertion
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(pgx.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO function`).
		WithArgs("test-function", "test description", []byte("binary data")).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))
	mock.ExpectExec("INSERT INTO environment").
		WithArgs(1, "META_TYPE", "default").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectExec("INSERT INTO environment").
		WithArgs(1, "KEY", "value").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("test-function", "test description", `{"META_TYPE":"default","KEY":"value"}`, []byte("binary data"))
	w := httptest.NewRecorder()

	handler(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status code 201, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}

	var response DeployResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response.ID != 1 {
		t.Errorf("Expected ID 1, got %d", response.ID)
	}

	if response.Name != "test-function" {
		t.Errorf("Expected name 'test-function', got '%s'", response.Name)
	}

	if response.IsUpdate {
		t.Error("Expected IsUpdate to be false for new function")
	}
}

func TestUnitDeploy_Returns200OKForFunctionUpdate(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	createdAt := time.Now().Add(-24 * time.Hour)
	updatedAt := time.Now()

	// Set up mock expectations for function update
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("existing-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))
	mock.ExpectQuery(`UPDATE function`).
		WithArgs("updated description", []byte("updated binary"), 1).
		WillReturnRows(pgxmock.NewRows([]string{"created_at", "updated_at"}).
			AddRow(createdAt, updatedAt))
	mock.ExpectExec("DELETE FROM environment").
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))
	mock.ExpectExec("INSERT INTO environment").
		WithArgs(1, "META_TYPE", "default").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("existing-function", "updated description", `{"META_TYPE":"default"}`, []byte("updated binary"))
	w := httptest.NewRecorder()

	handler(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response DeployResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if !response.IsUpdate {
		t.Error("Expected IsUpdate to be true for existing function")
	}
}

func TestUnitDeploy_ResponseBodyContainsCorrectJSONStructure(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	createdAt := time.Now()
	updatedAt := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(pgx.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO function`).
		WithArgs("test-function", "description", []byte("binary")).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))
	mock.ExpectExec("INSERT INTO environment").
		WithArgs(1, "META_TYPE", "default").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("test-function", "description", `{"META_TYPE":"default"}`, []byte("binary"))
	w := httptest.NewRecorder()

	handler(w, req)

	var response DeployResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Response body is not valid JSON: %v", err)
	}

	// Verify all required fields exist
	if response.ID == 0 {
		t.Error("Response missing 'id' field")
	}
	if response.Name == "" {
		t.Error("Response missing 'name' field")
	}
	if response.CreatedAt.IsZero() {
		t.Error("Response missing 'created_at' field")
	}
	if response.UpdatedAt.IsZero() {
		t.Error("Response missing 'updated_at' field")
	}
}

func TestUnitDeploy_SetsContentTypeHeader(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	createdAt := time.Now()
	updatedAt := time.Now()

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(pgx.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO function`).
		WithArgs("test-function", "", []byte("binary")).
		WillReturnRows(pgxmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, createdAt, updatedAt))
	mock.ExpectExec("INSERT INTO environment").
		WithArgs(1, "META_TYPE", "default").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))
	mock.ExpectCommit()

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("test-function", "", `{"META_TYPE":"default"}`, []byte("binary"))
	w := httptest.NewRecorder()

	handler(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

func TestUnitDeploy_Returns400BadRequestForParseErrors(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	handler := Deploy(db, nil, nil)
	// Create invalid request (not multipart)
	req := httptest.NewRequest("POST", "/api/deploy", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response")
	}
}

func TestUnitDeploy_Returns400BadRequestForValidationErrors(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	handler := Deploy(db, nil, nil)
	// Create request without required "name" field
	req := createTestDeployRequest("", "", "", []byte("binary"))
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response")
	}
}

func TestUnitDeploy_Returns500InternalServerErrorForDatabaseErrors(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	// Set up mock to return database error
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(pgx.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO function`).
		WillReturnError(pgx.ErrTxClosed) // Simulate database error
	mock.ExpectRollback()

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("test-function", "description", `{"META_TYPE":"default"}`, []byte("binary"))
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}

	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response")
	}
}

func TestUnitDeploy_ErrorResponseContainsJSONErrorMessage(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	handler := Deploy(db, nil, nil)
	req := httptest.NewRequest("POST", "/api/deploy", bytes.NewBufferString("invalid"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Error response is not valid JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in ErrorResponse.Error field")
	}
}

func TestUnitDeploy_HandlesContextTimeout(t *testing.T) {
	mock, db := createMockDB(t)
	defer mock.Close()

	// Create a context that will timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	// Wait a bit to ensure context is expired
	time.Sleep(10 * time.Millisecond)

	mock.ExpectBegin()
	mock.ExpectQuery("SELECT id, created_at, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(ctx.Err()) // Context timeout error

	handler := Deploy(db, nil, nil)
	req := createTestDeployRequest("test-function", "description", `{"META_TYPE":"default"}`, []byte("binary"))
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler(w, req)

	// Handler should return 500 for database errors including context timeout
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500 on context timeout, got %d", w.Code)
	}
}
