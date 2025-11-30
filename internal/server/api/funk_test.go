// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - File operations: Real (temporary file creation for test binaries)

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"trezo-funk/internal/database"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"
	"github.com/go-chi/chi/v5"
)

// createMockDBForFunk creates a *database.DB with a mock pool for funk handler testing
func createMockDBForFunk(t *testing.T) (pgxmock.PgxPoolIface, *database.DB) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	db := &database.DB{Pool: mock}
	return mock, db
}

func TestFunk_Returns200OKWithJSONOutput(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	// Create a test binary that outputs JSON
	tmpDir := t.TempDir()
	testBinary := filepath.Join(tmpDir, "test-binary")
	testScript := `#!/bin/sh
echo '{"result":"success","input":"$1"}' > "$JSON_OUT"
`
	if err := os.WriteFile(testBinary, []byte(testScript), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	updatedAt := time.Now()

	// Set up mock expectations in the order they are called:
	// 1. GetFunctionMetadata
	// 2. GetFunctionBinary (called in validateBinaryInMemory)
	// 3. GetFunctionBinary (called in ensureBinaryReadyForExecution)
	// 4. GetFunctionEnvVars (called in executeFunction)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db)
	
	// Create request with function name in URL
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	
	// Set up chi router context with URL param
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	// Verify output is valid JSON
	var output map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &output); err != nil {
		t.Errorf("Response body is not valid JSON: %v", err)
	}
}

func TestFunk_SetsContentTypeHeader(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	tmpDir := t.TempDir()
	testBinary := filepath.Join(tmpDir, "test-binary")
	testScript := `#!/bin/sh
echo '{"result":"success"}' > "$JSON_OUT"
`
	if err := os.WriteFile(testBinary, []byte(testScript), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	updatedAt := time.Now()

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

func TestFunk_Returns404NotFoundForNonExistentFunction(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	// Mock returns error for non-existent function
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("non-existent").
		WillReturnError(pgx.ErrNoRows)

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/non-existent", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "non-existent")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if !strings.Contains(errorResp.Error, "not found") {
		t.Errorf("Expected error message to contain 'not found', got '%s'", errorResp.Error)
	}
}

func TestFunk_Returns400BadRequestForInvalidJSON(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if !strings.Contains(errorResp.Error, "valid JSON") {
		t.Errorf("Expected error message to contain 'valid JSON', got '%s'", errorResp.Error)
	}
}

func TestFunk_Returns400BadRequestWhenDataFieldMissing(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	tmpDir := t.TempDir()
	testBinary := filepath.Join(tmpDir, "test-binary")
	testScript := `#!/bin/sh
echo '{"result":"success"}' > "$JSON_OUT"
`
	if err := os.WriteFile(testBinary, []byte(testScript), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	updatedAt := time.Now()

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db)
	// Request without "data" field
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString(`{"other":"field"}`))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if !strings.Contains(errorResp.Error, "data") {
		t.Errorf("Expected error message to contain 'data', got '%s'", errorResp.Error)
	}
}

func TestFunk_Returns400BadRequestWhenFunctionNameEmpty(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "") // Empty function name
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if !strings.Contains(errorResp.Error, "function name") {
		t.Errorf("Expected error message to contain 'function name', got '%s'", errorResp.Error)
	}
}

func TestFunk_Returns500InternalServerErrorForExecutionErrors(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	tmpDir := t.TempDir()
	testBinary := filepath.Join(tmpDir, "test-binary")
	// Create a binary that will fail (invalid script)
	testScript := `#!/bin/sh
invalid-command-that-does-not-exist-12345
echo '{"result":"error"}' > "$JSON_OUT"
`
	if err := os.WriteFile(testBinary, []byte(testScript), 0755); err != nil {
		t.Fatalf("Failed to create test binary: %v", err)
	}

	updatedAt := time.Now()

	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, updatedAt))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery(`SELECT "binary" FROM function WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"binary"}).
			AddRow([]byte(testScript)))
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response")
	}
}

func TestFunk_ErrorResponseContainsJSONErrorMessage(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Error response is not valid JSON: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in ErrorResponse.Error field")
	}
}

func TestFunk_HandlesRequestSizeLimit(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	// Create a request body larger than 100 MB
	largeData := make([]byte, 101*1024*1024) // 101 MB
	for i := range largeData {
		largeData[i] = 'a'
	}

	requestBody := map[string]interface{}{
		"data": string(largeData),
	}
	requestJSON, _ := json.Marshal(requestBody)

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBuffer(requestJSON))
	req.Header.Set("Content-Type", "application/json")
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	// Request should be rejected due to size limit
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400 for oversized request, got %d", w.Code)
	}
}

func TestFunk_HandlesContextTimeout(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	// Create a context that will timeout
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(10 * time.Millisecond)

	// Mock returns context timeout error
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnError(ctx.Err())

	handler := Funk(db)
	req := httptest.NewRequest("POST", "/api/funk/test-function", bytes.NewBufferString(`{"data":{"key":"value"}}`))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(ctx)
	
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()

	handler(w, req)

	// Handler should return 500 for execution errors including context timeout
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500 on context timeout, got %d", w.Code)
	}
}

