// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)

package public

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"trezo-funk/internal/database"

	"github.com/pashagolub/pgxmock/v3"
)

// createMockDBForHealth creates a *database.DB with a mock pool for health handler testing
func createMockDBForHealth(t *testing.T, pingErr error) *database.DB {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	
	// Set up ping expectation - will be called with context from handler
	if pingErr != nil {
		mock.ExpectPing().WillReturnError(pingErr)
	} else {
		mock.ExpectPing()
	}
	
	db := &database.DB{Pool: mock}
	return db
}

func TestUnitHealth_Returns200WithConnectedStatus(t *testing.T) {
	mockDB := createMockDBForHealth(t, nil) // Database is healthy

	handler := Health(mockDB)
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}

	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}

	if response["database"] != "connected" {
		t.Errorf("Expected database status 'connected', got '%s'", response["database"])
	}
}

func TestUnitHealth_Returns200WithDisconnectedStatus(t *testing.T) {
	mockDB := createMockDBForHealth(t, errors.New("connection failed"))

	handler := Health(mockDB)
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", w.Header().Get("Content-Type"))
	}

	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}

	if response["database"] != "disconnected" {
		t.Errorf("Expected database status 'disconnected', got '%s'", response["database"])
	}
}

func TestUnitHealth_SetsContentTypeHeader(t *testing.T) {
	mockDB := createMockDBForHealth(t, nil)

	handler := Health(mockDB)
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

func TestUnitHealth_ResponseBodyContainsValidJSON(t *testing.T) {
	mockDB := createMockDBForHealth(t, nil)

	handler := Health(mockDB)
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	handler(w, req)

	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Response body is not valid JSON: %v", err)
	}

	// Verify required fields exist
	if _, ok := response["status"]; !ok {
		t.Error("Response missing 'status' field")
	}

	if _, ok := response["database"]; !ok {
		t.Error("Response missing 'database' field")
	}
}

func TestUnitHealth_HandlesContextTimeout(t *testing.T) {
	// Create a context that will timeout to simulate ping failure
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()
	time.Sleep(10 * time.Millisecond) // Ensure context is expired
	
	mockDB := createMockDBForHealth(t, timeoutCtx.Err()) // Context timeout error

	handler := Health(mockDB)
	req := httptest.NewRequest("GET", "/health", nil)
	// Create a context that will timeout quickly for the request
	reqCtx, reqCancel := context.WithTimeout(req.Context(), 100*time.Millisecond)
	defer reqCancel()
	req = req.WithContext(reqCtx)

	w := httptest.NewRecorder()

	handler(w, req)

	// Handler should still return 200 even if ping times out
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	// Database status should be disconnected due to timeout
	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response["database"] != "disconnected" {
		t.Errorf("Expected database status 'disconnected' on timeout, got '%s'", response["database"])
	}
}

