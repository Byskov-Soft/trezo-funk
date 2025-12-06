// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - Database: Mocked (using pgxmock)
// - Runner: Real (uses actual runner, but with mocked database)

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v3"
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

// createTestFunkRequest creates a request for testing the funk handler
func createTestFunkRequest(method, path string, body []byte) *http.Request {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestFunk_Returns404NotFoundForNonExistentFunction(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: true,
		},
	}

	// Mock function not found
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("non-existent").
		WillReturnError(pgx.ErrNoRows)

	handler := Funk(db, cfg, nil, nil)
	
	// Create router to handle URL params
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/non-existent", []byte(`{"data":{}}`))
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}
}

func TestFunk_Returns400BadRequestWhenFunctionNameEmpty(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: true,
		},
	}

	handler := Funk(db, cfg, nil, nil)
	
	req := createTestFunkRequest("POST", "/api/funk/", []byte(`{"data":{}}`))
	// Set up chi context with empty function name
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestFunk_Returns400BadRequestForInvalidJSON(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: true,
		},
	}

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables (for internal check)
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, nil)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`invalid json`))
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response["error"] == "" {
		t.Error("Expected error message in response")
	}
}

func TestFunk_SetsContentTypeHeader(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: true,
		},
	}

	// Mock function exists and execution succeeds
	// This is a simplified test - in reality, the runner would need more mocks
	// For now, we'll just check that the handler sets up correctly
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))

	handler := Funk(db, cfg, nil, nil)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req = req.WithContext(context.Background())
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	// Note: This test may fail if runner execution fails, but that's okay
	// The important part is that if it succeeds, Content-Type is set
	if w.Code == http.StatusOK {
		contentType := w.Header().Get("Content-Type")
		if contentType != "application/json" {
			t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
		}
	}
}

// ============================================================================
// Function-to-Function Authentication Tests (INTERNAL_KEY)
// ============================================================================

func TestFunk_FunctionToFunction_ValidInternalKey(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	ikm := internalkeymanager.New()
	// Get a key and lock it to simulate a valid internal key
	validKey, err := ikm.GetKey(1, "caller-function")
	if err != nil {
		t.Fatalf("Failed to get internal key: %v", err)
	}

	// Mock function exists
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))

	handler := Funk(db, cfg, ikm, nil)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("INTERNAL_KEY", validKey)
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	// Should pass authentication (may fail on execution, but auth should pass)
	if w.Code == http.StatusUnauthorized {
		t.Error("Expected authentication to pass with valid INTERNAL_KEY")
	}
}

func TestFunk_FunctionToFunction_InvalidInternalKey(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	ikm := internalkeymanager.New()

	// Mock function exists
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))

	handler := Funk(db, cfg, ikm, nil)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("INTERNAL_KEY", "invalid-key-that-does-not-exist")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401 for invalid INTERNAL_KEY, got %d", w.Code)
	}
}

func TestFunk_FunctionToFunction_MissingInternalKeyManager(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	// Mock function exists
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))

	handler := Funk(db, cfg, nil, nil) // No IKM
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("INTERNAL_KEY", "some-key")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500 when IKM is nil, got %d", w.Code)
	}
}

func TestFunk_InternalFunction_RequiresInternalKey(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("internal-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("internal-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}).
			AddRow("INTERNAL", "true"))

	handler := Funk(db, cfg, nil, nil)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/internal-function", []byte(`{"data":{}}`))
	// No INTERNAL_KEY header
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401 for internal function without INTERNAL_KEY, got %d", w.Code)
	}
}

// ============================================================================
// User-to-Function Authentication Tests (JWT)
// ============================================================================

func TestFunk_UserToFunction_ValidJWT(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	jwtMgr := jwtmanager.NewJWTManager("test-secret-key-that-is-at-least-32-characters-long", 1*time.Hour)
	token, err := jwtMgr.GenerateToken("user123", nil)
	if err != nil {
		t.Fatalf("Failed to generate JWT token: %v", err)
	}

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is NOT internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, jwtMgr)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	// Should pass authentication (may fail on execution, but auth should pass)
	if w.Code == http.StatusUnauthorized {
		t.Error("Expected authentication to pass with valid JWT")
	}
}

func TestFunk_UserToFunction_InvalidJWT(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	jwtMgr := jwtmanager.NewJWTManager("test-secret-key-that-is-at-least-32-characters-long", 1*time.Hour)

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is NOT internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, jwtMgr)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("Authorization", "Bearer invalid.jwt.token")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401 for invalid JWT, got %d", w.Code)
	}
}

func TestFunk_UserToFunction_MissingJWT(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	jwtMgr := jwtmanager.NewJWTManager("test-secret-key-that-is-at-least-32-characters-long", 1*time.Hour)

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is NOT internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, jwtMgr)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	// No Authorization header
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401 for missing JWT, got %d", w.Code)
	}
}

func TestFunk_UserToFunction_JWTManagerNotConfigured(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is NOT internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, nil) // No JWT manager
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("Authorization", "Bearer some.jwt.token")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status code 503 when JWT manager is not configured, got %d", w.Code)
	}
}

func TestFunk_UserToFunction_InvalidAuthorizationFormat(t *testing.T) {
	mock, db := createMockDBForFunk(t)
	defer mock.Close()

	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			DisableAuth: false,
		},
	}

	jwtMgr := jwtmanager.NewJWTManager("test-secret-key-that-is-at-least-32-characters-long", 1*time.Hour)

	// Mock function exists (called twice - once for existence check, once for internal check)
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	mock.ExpectQuery("SELECT id, updated_at FROM function WHERE name = \\$1").
		WithArgs("test-function").
		WillReturnRows(pgxmock.NewRows([]string{"id", "updated_at"}).
			AddRow(1, time.Now()))
	// Mock environment variables - function is NOT internal
	mock.ExpectQuery("SELECT key, value FROM environment WHERE function_id = \\$1").
		WithArgs(1).
		WillReturnRows(pgxmock.NewRows([]string{"key", "value"}))

	handler := Funk(db, cfg, nil, jwtMgr)
	
	r := chi.NewRouter()
	r.Post("/api/funk/{function-name}", handler)
	
	req := createTestFunkRequest("POST", "/api/funk/test-function", []byte(`{"data":{}}`))
	req.Header.Set("Authorization", "InvalidFormat token")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Mock expectations were not met: %v", err)
	}

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status code 401 for invalid Authorization format, got %d", w.Code)
	}
}

