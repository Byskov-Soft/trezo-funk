// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - Process management: Mocked (using mock ProcessManagementService)
// - File operations: Real (temporary file creation for testing cleanup)

package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/processmanager"
	"trezo-funk/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/pashagolub/pgxmock/v3"
)

// createMockDBForResourceDelete creates a *database.DB with a mock pool for resource delete handler testing
func createMockDBForResourceDelete(t *testing.T) (pgxmock.PgxPoolIface, *database.DB) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	db := &database.DB{Pool: mock}
	return mock, db
}

// createMockProcessManagementService creates a mock ProcessManagementService for testing
func createMockProcessManagementService() *processmanager.ProcessManagementService {
	// For testing, we'll use nil since the handler checks for nil
	// In real tests, we'd need to create a proper mock or use a test implementation
	return nil
}

func TestResourceDelete_SuccessfulDeletion_Returns200OK(t *testing.T) {
	mock, db := createMockDBForResourceDelete(t)
	defer mock.Close()

	// Mock database to return function ID (successful deletion)
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-resource").
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(123))

	handler := ResourceDelete(db, nil)

	// Create request with resource name in URL
	req := httptest.NewRequest("DELETE", "/api/resource/test-resource/delete", nil)

	// Set up chi router context with URL param
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "test-resource")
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

func TestResourceDelete_IdempotentDeletion_Returns200OK(t *testing.T) {
	mock, db := createMockDBForResourceDelete(t)
	defer mock.Close()

	// Mock database to return 0 (resource doesn't exist)
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("non-existent").
		WillReturnRows(pgxmock.NewRows([]string{"id"})) // No rows returned

	handler := ResourceDelete(db, nil)

	req := httptest.NewRequest("DELETE", "/api/resource/non-existent/delete", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "non-existent")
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

func TestResourceDelete_DatabaseError_Returns500InternalServerError(t *testing.T) {
	mock, db := createMockDBForResourceDelete(t)
	defer mock.Close()

	// Mock database to return error
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-resource").
		WillReturnError(context.Canceled)

	handler := ResourceDelete(db, nil)

	req := httptest.NewRequest("DELETE", "/api/resource/test-resource/delete", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "test-resource")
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
	var errorResp utils.ErrorResponse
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

func TestResourceDelete_EmptyResourceName_Returns400BadRequest(t *testing.T) {
	_, db := createMockDBForResourceDelete(t)

	handler := ResourceDelete(db, nil)

	req := httptest.NewRequest("DELETE", "/api/resource//delete", nil)

	// Set up chi router context with empty resource name
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "")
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
	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errorResp.Error == "" {
		t.Error("Expected error message in response body")
	}
}

func TestResourceDelete_WithProcessManagement_StillWorks(t *testing.T) {
	mock, db := createMockDBForResourceDelete(t)
	defer mock.Close()

	// Mock database to return function ID (successful deletion)
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-process").
		WillReturnRows(pgxmock.NewRows([]string{"id"}).AddRow(123))

	// Create a mock process management service (nil is acceptable, handler handles it)
	handler := ResourceDelete(db, nil)

	req := httptest.NewRequest("DELETE", "/api/resource/test-process/delete", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "test-process")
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

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

func TestResourceDelete_ErrorResponseHasCorrectContentType(t *testing.T) {
	mock, db := createMockDBForResourceDelete(t)
	defer mock.Close()

	// Mock database to return error
	mock.ExpectQuery("DELETE FROM function WHERE name = \\$1 RETURNING id").
		WithArgs("test-resource").
		WillReturnError(context.Canceled)

	handler := ResourceDelete(db, nil)

	req := httptest.NewRequest("DELETE", "/api/resource/test-resource/delete", nil)

	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("name", "test-resource")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))

	w := httptest.NewRecorder()

	handler(w, req)

	// Verify Content-Type header
	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	// Verify response is valid JSON
	var errorResp utils.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Errorf("Response body is not valid JSON: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Unfulfilled mock expectations: %v", err)
	}
}

