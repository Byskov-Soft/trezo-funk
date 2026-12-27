// API tests for JWT authentication
// These tests verify the complete JWT authentication flow including login, token validation, and expiration

package apitests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// getLoginFunctionBinary returns the compiled login function binary
func getLoginFunctionBinary(t *testing.T) []byte {
	t.Helper()
	binaryPath := filepath.Join("testdata", "login-function")
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatalf("Failed to read login function binary: %v", err)
	}
	return binary
}

// TestLoginFlow_API tests the complete login flow
func TestLoginFlow_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)
	loginURL := fmt.Sprintf("%s/api/auth/login", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	loginFunctionName := "auth-login"
	description := "Auth-login function for JWT authentication"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "default") // No PROCESS=true

	// Read login function binary
	binary := getLoginFunctionBinary(t)

	// Note: We don't clean up the login function here because it's a shared resource
	// used by other tests via getJWTToken(). Other tests rely on ensureLoginFunctionDeployed()
	// which will handle redeployment if needed.

	// Deploy login function
	req := createMultipartFormRequest(t, deployURL, loginFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy login function: %v", err)
	}
	resp.Body.Close()

	// Accept both 201 (created) and 200 (updated) status codes
	// The login function might already exist from ensureLoginFunctionDeployed()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201 or 200 for deploy, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Test login with valid credentials
	loginRequestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	loginRequestJSON, err := json.Marshal(loginRequestBody)
	if err != nil {
		t.Fatalf("Failed to marshal login request: %v", err)
	}

	loginReq, err := http.NewRequest("POST", loginURL, bytes.NewReader(loginRequestJSON))
	if err != nil {
		t.Fatalf("Failed to create login request: %v", err)
	}
	loginReq.Header.Set("Content-Type", "application/json")

	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("Failed to call login endpoint: %v", err)
	}
	defer loginResp.Body.Close()

	// Verify login response
	if loginResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("Expected status code 200 for login, got %d. Response: %s", loginResp.StatusCode, string(body))
	}

	// Parse login response
	var loginResponse struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginResponse); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}

	if loginResponse.Token == "" {
		t.Fatal("Expected non-empty JWT token in login response")
	}

	// Verify token format (should have 3 dot-separated parts)
	parts := bytes.Split([]byte(loginResponse.Token), []byte("."))
	if len(parts) != 3 {
		t.Errorf("Expected JWT token to have 3 parts, got %d", len(parts))
	}

	// Test using JWT token to call a function
	// First, deploy a test function
	testFunctionName := fmt.Sprintf("test-jwt-funk-%d", time.Now().UnixNano())
	testBinary := getTestFunctionBinary(t)
	testEnvJSON := addMetaTypeToEnvJSON(t, `{}`, "default")
	testReq := createMultipartFormRequest(t, deployURL, testFunctionName, "Test function for JWT", testEnvJSON, testBinary)
	testResp, err := client.Do(testReq)
	if err != nil {
		t.Fatalf("Failed to deploy test function: %v", err)
	}
	testResp.Body.Close()

	defer func() {
		ctx := context.Background()
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", testFunctionName)
	}()

	// Call function with JWT token
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, testFunctionName)
	funkRequestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "hello from JWT test",
		},
	}
	funkRequestJSON, err := json.Marshal(funkRequestBody)
	if err != nil {
		t.Fatalf("Failed to marshal funk request: %v", err)
	}

	funkReq, err := http.NewRequest("POST", funkURL, bytes.NewReader(funkRequestJSON))
	if err != nil {
		t.Fatalf("Failed to create funk request: %v", err)
	}
	funkReq.Header.Set("Content-Type", "application/json")
	funkReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", loginResponse.Token))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to call function with JWT: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify function execution succeeded
	if funkResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 200 for function call with JWT, got %d. Response: %s", funkResp.StatusCode, string(body))
	}
}

// TestLoginFailure_API tests login with invalid credentials
func TestLoginFailure_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)
	loginURL := fmt.Sprintf("%s/api/auth/login", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	client := &http.Client{Timeout: 30 * time.Second}

	// Deploy auth-login function with LOGIN_FORCE_FAILURE=true to force failure
	loginFunctionName := "auth-login"
	description := "Auth-login function for JWT authentication (failure test)"
	envJSON := addMetaTypeToEnvJSON(t, `{"LOGIN_FORCE_FAILURE":"true"}`, "default")
	binary := getLoginFunctionBinary(t)

	// Deploy login function with failure flag
	req := createMultipartFormRequest(t, deployURL, loginFunctionName, description, envJSON, binary)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy login function: %v", err)
	}
	resp.Body.Close()

	// Accept both 201 (created) and 200 (updated) status codes
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201 or 200 for deploy, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Clean up: restore login function to normal (without failure flag) after test
	defer func() {
		normalEnvJSON := addMetaTypeToEnvJSON(t, `{}`, "default")
		restoreReq := createMultipartFormRequest(t, deployURL, loginFunctionName, "Login function for API tests", normalEnvJSON, binary)
		restoreResp, _ := client.Do(restoreReq)
		if restoreResp != nil {
			restoreResp.Body.Close()
		}
	}()

	// Test login (will fail because LOGIN_FORCE_FAILURE=true)
	loginRequestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	loginRequestJSON, err := json.Marshal(loginRequestBody)
	if err != nil {
		t.Fatalf("Failed to marshal login request: %v", err)
	}

	loginReq, err := http.NewRequest("POST", loginURL, bytes.NewReader(loginRequestJSON))
	if err != nil {
		t.Fatalf("Failed to create login request: %v", err)
	}
	loginReq.Header.Set("Content-Type", "application/json")

	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("Failed to call login endpoint: %v", err)
	}
	defer loginResp.Body.Close()

	// Verify login failed with 401
	if loginResp.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("Expected status code 401 for failed login, got %d. Response: %s", loginResp.StatusCode, string(body))
	}

	// Parse error response
	var errorResponse struct {
		Error  string `json:"error"`
		Reason string `json:"reason,omitempty"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errorResponse.Error != "authentication failed" {
		t.Errorf("Expected error 'authentication failed', got '%s'", errorResponse.Error)
	}
}

// TestBlockedFunkLoginRoute_API tests that /api/funk/auth-login returns 404
func TestBlockedFunkLoginRoute_API(t *testing.T) {
	serverURL := getServerURL()
	blockedURL := fmt.Sprintf("%s/api/funk/auth-login", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Try to call /api/funk/login directly
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", blockedURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to call blocked route: %v", err)
	}
	defer resp.Body.Close()

	// Verify route is blocked (404)
	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 404 for blocked route, got %d. Response: %s", resp.StatusCode, string(body))
	}
}

// TestLoginFunctionDeploymentRestriction_API tests that login function cannot be deployed with PROCESS=true
func TestLoginFunctionDeploymentRestriction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Test data
	loginFunctionName := "auth-login"
	description := "Auth-login function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "process") // Try to deploy as process

	// Read login function binary
	binary := getLoginFunctionBinary(t)

	// Try to deploy login function with PROCESS=true
	req := createMultipartFormRequest(t, deployURL, loginFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy login function: %v", err)
	}
	defer resp.Body.Close()

	// Verify deployment is rejected
	if resp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 400 for invalid deployment, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Parse error response
	var errorResponse struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if !contains(errorResponse.Error, "login function cannot be deployed as a long-running process") {
		t.Errorf("Expected error about login function restriction, got: %s", errorResponse.Error)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// getSignUpFunctionBinary returns the compiled sign-up function binary
func getSignUpFunctionBinary(t *testing.T) []byte {
	t.Helper()
	binaryPath := filepath.Join("testdata", "sign-up-function")
	binary, err := os.ReadFile(binaryPath)
	if err != nil {
		t.Fatalf("Failed to read sign-up function binary: %v", err)
	}
	return binary
}

// TestSignUpFlow_API tests the complete sign-up flow
func TestSignUpFlow_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)
	signUpURL := fmt.Sprintf("%s/api/auth/sign-up", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	signUpFunctionName := "auth-sign-up"
	description := "Auth-sign-up function for user registration"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "default") // No PROCESS=true

	// Read sign-up function binary
	binary := getSignUpFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", signUpFunctionName)
	}()

	// Deploy sign-up function
	req := createMultipartFormRequest(t, deployURL, signUpFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy sign-up function: %v", err)
	}
	resp.Body.Close()

	// Accept both 201 (created) and 200 (updated) status codes
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201 or 200 for deploy, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Test sign-up with valid data
	signUpRequestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "newuser",
			"email":    "newuser@example.com",
		},
	}
	signUpRequestJSON, err := json.Marshal(signUpRequestBody)
	if err != nil {
		t.Fatalf("Failed to marshal sign-up request: %v", err)
	}

	signUpReq, err := http.NewRequest("POST", signUpURL, bytes.NewReader(signUpRequestJSON))
	if err != nil {
		t.Fatalf("Failed to create sign-up request: %v", err)
	}
	signUpReq.Header.Set("Content-Type", "application/json")

	signUpResp, err := client.Do(signUpReq)
	if err != nil {
		t.Fatalf("Failed to call sign-up endpoint: %v", err)
	}
	defer signUpResp.Body.Close()

	// Verify sign-up response
	if signUpResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(signUpResp.Body)
		t.Fatalf("Expected status code 200 for sign-up, got %d. Response: %s", signUpResp.StatusCode, string(body))
	}

	// Verify response is valid JSON (no format restrictions)
	var signUpResponse map[string]interface{}
	if err := json.NewDecoder(signUpResp.Body).Decode(&signUpResponse); err != nil {
		body, _ := io.ReadAll(signUpResp.Body)
		t.Fatalf("Failed to parse sign-up response as JSON: %v. Response body: %s", err, string(body))
	}

	// Verify response has expected fields (flexible format)
	if signUpResponse["success"] == nil && signUpResponse["user_id"] == nil {
		t.Errorf("Expected sign-up response to have success or user_id field, got: %v", signUpResponse)
	}
}

// TestBlockedFunkSignUpRoute_API tests that /api/funk/auth-sign-up returns 404
func TestBlockedFunkSignUpRoute_API(t *testing.T) {
	serverURL := getServerURL()
	blockedURL := fmt.Sprintf("%s/api/funk/auth-sign-up", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Try to call /api/funk/auth-sign-up directly
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"email":    "test@example.com",
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request: %v", err)
	}

	req, err := http.NewRequest("POST", blockedURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to call blocked route: %v", err)
	}
	defer resp.Body.Close()

	// Verify route is blocked (404)
	if resp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 404 for blocked route, got %d. Response: %s", resp.StatusCode, string(body))
	}
}

// TestSignUpFunctionDeploymentRestriction_API tests that sign-up function cannot be deployed with PROCESS=true
func TestSignUpFunctionDeploymentRestriction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Test data
	signUpFunctionName := "auth-sign-up"
	description := "Auth-sign-up function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "process") // Try to deploy as process

	// Read sign-up function binary
	binary := getSignUpFunctionBinary(t)

	// Try to deploy sign-up function with PROCESS=true
	req := createMultipartFormRequest(t, deployURL, signUpFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy sign-up function: %v", err)
	}
	defer resp.Body.Close()

	// Verify deployment is rejected
	if resp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 400 for invalid deployment, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Parse error response
	var errorResponse struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errorResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if !contains(errorResponse.Error, "sign-up function cannot be deployed as a long-running process") {
		t.Errorf("Expected error about sign-up function restriction, got: %s", errorResponse.Error)
	}
}
