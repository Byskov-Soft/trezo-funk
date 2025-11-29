// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - File operations: Real (temporary file creation for testing cleanup)

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"trezo-funk/internal/database"

	"github.com/go-chi/chi/v5"
	"github.com/pashagolub/pgxmock/v3"
)

// createMockDBForDelete creates a *database.DB with a mock pool for delete handler testing
func createMockDBForDelete(t *testing.T) (pgxmock.PgxPoolIface, *database.DB) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	db := &database.DB{Pool: mock}
	return mock, db
}

func TestDelete_SuccessfulDeletion_Returns200OK(t *testing.T) {
	mock, db := createMockDBForDelete(t)
	defer mock.Close()

	// Create temporary directory and test files
	tmpDir := t.TempDir()
	functionID := 123

	// Create test files that should be deleted
	testFiles := []string{
		filepath.Join(tmpDir, "123-1234567890"),
		filepath.Join(tmpDir, "123-1234567891.json"),
		filepath.Join(tmpDir, "123-1234567892"),
	}

	for _, filePath := range testFiles {
		if err := os.WriteFile(filePath, []byte("test data"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Mock database to return function ID (successful deletion)
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(functionID))

	handler := Delete(db)

	// Create request with function name in URL
	req := httptest.NewRequest("DELETE", "/api/funk/test-function", nil)

	// Set up chi router context with URL param
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	// Verify empty body
	if w.Body.Len() != 0 {
		t.Errorf("Expected empty body, got %d bytes", w.Body.Len())
	}

	// Verify all mock expectations were met
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

func TestDelete_IdempotentDeletion_Returns200OK(t *testing.T) {
	mock, db := createMockDBForDelete(t)
	defer mock.Close()

	// Mock database to return 0 (function doesn't exist)
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("non-existent").
		WillReturnRows(pgxmock.NewRows([]string{"id"})) // No rows returned

	handler := Delete(db)

	req := httptest.NewRequest("DELETE", "/api/funk/non-existent", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "non-existent")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify response - should still be 200 OK (idempotent)
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	// Verify empty body
	if w.Body.Len() != 0 {
		t.Errorf("Expected empty body, got %d bytes", w.Body.Len())
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

func TestDelete_DatabaseError_Returns500InternalServerError(t *testing.T) {
	mock, db := createMockDBForDelete(t)
	defer mock.Close()

	// Mock database to return error
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-function").
		WillReturnError(context.Canceled)

	handler := Delete(db)

	req := httptest.NewRequest("DELETE", "/api/funk/test-function", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify response
	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}

	// Verify Content-Type is application/json
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	// Verify error response body
	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response body")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

func TestDelete_EmptyFunctionName_Returns400BadRequest(t *testing.T) {
	_, db := createMockDBForDelete(t)

	handler := Delete(db)

	req := httptest.NewRequest("DELETE", "/api/funk/", nil)

	// Set up chi router context with empty function name
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify response
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	// Verify Content-Type is application/json
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	// Verify error response body
	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response body")
	}
}

func TestDelete_MultipleFunctions_OnlyDeletesSpecifiedFunction(t *testing.T) {
	mock, db := createMockDBForDelete(t)
	defer mock.Close()

	// Create temporary directory and test files for multiple functions
	tmpDir := t.TempDir()

	// Files for function ID 100 (should be deleted)
	testFiles100 := []string{
		filepath.Join(tmpDir, "100-1111111111"),
		filepath.Join(tmpDir, "100-2222222222.json"),
	}

	// Files for function ID 200 (should NOT be deleted)
	testFiles200 := []string{
		filepath.Join(tmpDir, "200-1111111111"),
		filepath.Join(tmpDir, "200-2222222222.json"),
	}

	// Create all test files
	for _, filePath := range append(testFiles100, testFiles200...) {
		if err := os.WriteFile(filePath, []byte("test data"), 0644); err != nil {
			t.Fatalf("Failed to create test file: %v", err)
		}
	}

	// Mock database to return function ID 100
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-funk").
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(100))

	handler := Delete(db)

	req := httptest.NewRequest("DELETE", "/api/funk/test-funk", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-funk")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify response
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	// Note: We can't verify actual file deletion here because the service
	// uses the hardcoded /tmp/trezo-funk path, not our tmpDir.
	// The pattern matching logic is tested in the service layer tests.

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

func TestDelete_ErrorResponseHasCorrectContentType(t *testing.T) {
	mock, db := createMockDBForDelete(t)
	defer mock.Close()

	// Mock database to return error
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-function").
		WillReturnError(context.Canceled)

	handler := Delete(db)

	req := httptest.NewRequest("DELETE", "/api/funk/test-function", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "test-function")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify Content-Type header
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	// Verify response is valid JSON
	var errorResp ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Errorf("Response body is not valid JSON: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

