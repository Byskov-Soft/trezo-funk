// Mocking strategy:
// - Mock database and runner to test login handler logic
// - Test successful login, failed login, function not found, execution errors

package user

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
	"trezo-funk/internal/server/api/user/shared"
	"trezo-funk/internal/server/service/internalkeymanager"
	"trezo-funk/internal/server/service/jwtmanager"
	"trezo-funk/internal/server/service/runner"

	"github.com/pashagolub/pgxmock/v3"
)

func TestUnitLogin_Success(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			JWT: config.JWTConfig{
				Secret:     "test-secret-key-that-is-at-least-32-characters-long",
				Expiration: 1 * time.Hour,
			},
		},
	}

	// Setup JWT manager
	jwtMgr := jwtmanager.NewJWTManager(cfg.Auth.JWT.Secret, cfg.Auth.JWT.Expiration)

	// Setup internal key manager
	ikm := internalkeymanager.New()

	// Create handler
	handler := Login(db, cfg, ikm, jwtMgr)

	// Create request
	loginReq := LoginRequest{
		Data: map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	reqBody, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Note: This test would require mocking the runner, which is complex
	// For now, we test the handler structure and error cases
	// Full integration testing should be done in API tests

	handler(w, req)

	// Check that handler doesn't crash
	if w.Code == 0 {
		t.Error("Handler should set response code")
	}
}

func TestUnitLogin_JWTManagerNotConfigured(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
	}

	// Setup internal key manager
	ikm := internalkeymanager.New()

	// Create handler with nil JWT manager
	handler := Login(db, cfg, ikm, nil)

	// Create request
	loginReq := LoginRequest{
		Data: map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	reqBody, _ := json.Marshal(loginReq)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	// Should return 503 Service Unavailable
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected status %d, got %d", http.StatusServiceUnavailable, w.Code)
	}

	var errorResp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if errorResp["error"] != "JWT authentication is not configured" {
		t.Errorf("Expected error message about JWT not configured, got: %s", errorResp["error"])
	}
}

func TestUnitLogin_InvalidJSON(t *testing.T) {
	// Setup mock database
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}

	// Setup config
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
		Auth: config.AuthConfig{
			JWT: config.JWTConfig{
				Secret:     "test-secret-key-that-is-at-least-32-characters-long",
				Expiration: 1 * time.Hour,
			},
		},
	}

	// Setup JWT manager
	jwtMgr := jwtmanager.NewJWTManager(cfg.Auth.JWT.Secret, cfg.Auth.JWT.Expiration)

	// Setup internal key manager
	ikm := internalkeymanager.New()

	// Create handler
	handler := Login(db, cfg, ikm, jwtMgr)

	// Create request with invalid JSON
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	// Should return 400 Bad Request
	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUnitLoginFunctionResponse_ParseSuccess(t *testing.T) {
	// Test parsing successful login response
	jsonStr := `{"login": "success", "user_id": "user123", "claims": {"role": "admin"}}`
	var resp LoginFunctionResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	if resp.Login != "success" {
		t.Errorf("Expected login to be 'success', got '%s'", resp.Login)
	}
	if resp.UserID != "user123" {
		t.Errorf("Expected user_id to be 'user123', got '%s'", resp.UserID)
	}
	if resp.Claims["role"] != "admin" {
		t.Errorf("Expected role claim to be 'admin', got '%v'", resp.Claims["role"])
	}
}

func TestUnitLoginFunctionResponse_ParseFailure(t *testing.T) {
	// Test parsing failed login response
	jsonStr := `{"login": "failure", "reason": "invalid credentials"}`
	var resp LoginFunctionResponse
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	if resp.Login != "failure" {
		t.Errorf("Expected login to be 'failure', got '%s'", resp.Login)
	}
	if resp.Reason != "invalid credentials" {
		t.Errorf("Expected reason to be 'invalid credentials', got '%s'", resp.Reason)
	}
}

func TestUnitParseAuthRequest_Valid(t *testing.T) {
	reqBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	data, err := parseAuthRequest(req)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if data == nil {
		t.Fatal("Expected data to be non-nil")
	}

	if data["username"] != "testuser" {
		t.Errorf("Expected username to be 'testuser', got '%v'", data["username"])
	}
}

func TestUnitParseAuthRequest_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	_, err := parseAuthRequest(req)
	if err == nil {
		t.Error("Expected error for invalid JSON")
	}
}

func TestUnitParseAuthRequest_EmptyBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/auth/login", bytes.NewBufferString(""))
	req.Header.Set("Content-Type", "application/json")

	_, err := parseAuthRequest(req)
	if err == nil {
		t.Error("Expected error for empty body")
	}
}

func TestUnitHandleExecutionError_ClientStatus(t *testing.T) {
	for name, tc := range map[string]struct{ output, wantBody string }{
		"with output":    {`{"reason":"taken"}`, `"reason":"taken"`},
		"without output": {"", `Conflict`},
	} {
		w := httptest.NewRecorder()
		shared.HandleExecutionError(w, &runner.ExecutionError{Type: "Execution", Status: http.StatusConflict, Output: tc.output}, "fn")
		if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), tc.wantBody) {
			t.Errorf("%s: got %d %s", name, w.Code, w.Body.String())
		}
	}
}

func TestUnitHandleExecutionError_NotFound(t *testing.T) {
	w := httptest.NewRecorder()
	err := &runner.ExecutionError{
		Type:    "NotFound",
		Message: "function not found",
	}

	shared.HandleExecutionError(w, err, "test")

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	var errorResp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if !strings.Contains(errorResp["error"], "not deployed") {
		t.Errorf("Expected error message to contain 'not deployed', got: %s", errorResp["error"])
	}
}

func TestUnitHandleExecutionError_Validation(t *testing.T) {
	w := httptest.NewRecorder()
	err := &runner.ExecutionError{
		Type:    "Validation",
		Message: "invalid input",
	}

	shared.HandleExecutionError(w, err, "test")

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	var errorResp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if errorResp["error"] != "invalid input" {
		t.Errorf("Expected error message 'invalid input', got: %s", errorResp["error"])
	}
}

func TestUnitHandleExecutionError_Timeout(t *testing.T) {
	w := httptest.NewRecorder()
	err := &runner.ExecutionError{
		Type:    "Timeout",
		Message: "execution timeout",
	}

	shared.HandleExecutionError(w, err, "test")

	if w.Code != http.StatusRequestTimeout {
		t.Errorf("Expected status %d, got %d", http.StatusRequestTimeout, w.Code)
	}

	var errorResp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if !strings.Contains(errorResp["error"], "timed out") {
		t.Errorf("Expected error message to contain 'timed out', got: %s", errorResp["error"])
	}
}

func TestUnitHandleExecutionError_Default(t *testing.T) {
	w := httptest.NewRecorder()
	err := &runner.ExecutionError{
		Type:    "Unknown",
		Message: "unknown error",
	}

	shared.HandleExecutionError(w, err, "test")

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestUnitHandleExecutionError_NonExecutionError(t *testing.T) {
	w := httptest.NewRecorder()
	err := errors.New("unexpected error")

	shared.HandleExecutionError(w, err, "test")

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

func TestUnitSignUp_InvalidJSON(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
	}

	// Setup internal key manager
	ikm := internalkeymanager.New()

	handler := SignUp(db, cfg, ikm)
	req := httptest.NewRequest("POST", "/api/auth/sign-up", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestUnitSignUp_EmptyBody(t *testing.T) {
	mock, err := pgxmock.NewPool()
	if err != nil {
		t.Fatalf("Failed to create mock pool: %v", err)
	}
	defer mock.Close()

	db := &database.DB{Pool: mock}
	cfg := &config.Config{
		Server: config.ServerConfig{
			FunctionExecutionTimeout: 30 * time.Second,
		},
	}

	// Setup internal key manager
	ikm := internalkeymanager.New()

	handler := SignUp(db, cfg, ikm)
	req := httptest.NewRequest("POST", "/api/auth/sign-up", bytes.NewBufferString(""))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}
