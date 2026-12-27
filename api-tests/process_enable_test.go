// API tests for process enable endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow for enabling disabled long-running processes

package apitests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

// TestProcessEnable_Success_API tests successful process enable
func TestProcessEnable_Success_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy as a long-running process
	name := fmt.Sprintf("test-api-process-enable-%d", time.Now().UnixNano())
	description := "API test process for enable"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_ENABLE":"value1"}`, "process")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function as a process
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201 for deploy, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Wait a moment for process to start (or exit)
	time.Sleep(2 * time.Second)

	// Note: If process exited immediately, it won't be recognized as a process
	// because enabled flag is not set during deployment.
	// First, manually start it to set the enabled flag, making it a process
	startURL := fmt.Sprintf("%s/api/process/%s/start", serverURL, name)
	startReq, err := http.NewRequest("POST", startURL, nil)
	if err != nil {
		t.Fatalf("Failed to create start request: %v", err)
	}
	addAuthHeader(startReq, getAPIKey(t))
	startResp, err := client.Do(startReq)
	if err == nil {
		startResp.Body.Close()
		// Wait a moment for process to start (or exit)
		time.Sleep(1 * time.Second)
	}

	// Disable process first
	disableURL := fmt.Sprintf("%s/api/process/%s/disable", serverURL, name)
	disableReq, err := http.NewRequest("POST", disableURL, nil)
	if err != nil {
		t.Fatalf("Failed to create disable request: %v", err)
	}
	addAuthHeader(disableReq, getAPIKey(t))

	disableResp, err := client.Do(disableReq)
	if err != nil {
		t.Fatalf("Failed to disable process: %v", err)
	}
	disableResp.Body.Close()

	if disableResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(disableResp.Body)
		t.Fatalf("Expected status code 200 for disable, got %d. Response: %s", disableResp.StatusCode, string(body))
	}

	// Enable process
	enableURL := fmt.Sprintf("%s/api/process/%s/enable", serverURL, name)
	enableReq, err := http.NewRequest("POST", enableURL, nil)
	if err != nil {
		t.Fatalf("Failed to create enable request: %v", err)
	}
	addAuthHeader(enableReq, getAPIKey(t))

	enableResp, err := client.Do(enableReq)
	if err != nil {
		t.Fatalf("Failed to enable process: %v", err)
	}
	defer enableResp.Body.Close()

	// Verify response status
	if enableResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(enableResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", enableResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if enableResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", enableResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var responseData map[string]interface{}
	if err := json.NewDecoder(enableResp.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify response contains expected fields (JSON uses capitalized field names)
	if responseData["FunctionName"] != name {
		t.Errorf("Expected FunctionName=%s, got %v", name, responseData["FunctionName"])
	}
	// Note: Response may have Success or Enabled field depending on implementation
	success, hasSuccess := responseData["Success"].(bool)
	enabled, hasEnabled := responseData["Enabled"].(bool)
	if hasSuccess && !success {
		t.Errorf("Expected Success=true, got %v", responseData["Success"])
	}
	if hasEnabled && !enabled {
		t.Errorf("Expected Enabled=true, got %v", responseData["Enabled"])
	}
	if !hasSuccess && !hasEnabled {
		t.Errorf("Expected Success or Enabled field in response, got: %v", responseData)
	}

	// Verify process is enabled by checking status endpoint
	statusURL := fmt.Sprintf("%s/api/status", serverURL)
	statusReq, err := http.NewRequest("GET", statusURL, nil)
	if err != nil {
		t.Fatalf("Failed to create status request: %v", err)
	}
	addAuthHeader(statusReq, getAPIKey(t))

	statusResp, err := client.Do(statusReq)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}
	defer statusResp.Body.Close()

	if statusResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(statusResp.Body)
		t.Fatalf("Expected status code 200 for status, got %d. Response: %s", statusResp.StatusCode, string(body))
	}

	var statusData map[string]interface{}
	if err := json.NewDecoder(statusResp.Body).Decode(&statusData); err != nil {
		t.Fatalf("Failed to parse status response: %v", err)
	}

	functions, ok := statusData["functions"].([]interface{})
	if !ok {
		t.Fatalf("Expected functions array in status response")
	}

	// Find our function in the status
	for _, f := range functions {
		funcMap := f.(map[string]interface{})
		if funcMap["name"] == name {
			processStatus, ok := funcMap["process_status"].(map[string]interface{})
			if !ok {
				t.Errorf("Expected process_status object for process function")
				break
			}
			if enabled, ok := processStatus["enabled"].(bool); !ok || !enabled {
				t.Errorf("Expected enabled=true for enabled process, got %v", processStatus["enabled"])
			}
			break
		}
	}
}

// TestProcessEnable_NotFound_API tests enabling a non-existent function
func TestProcessEnable_NotFound_API(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Try to enable non-existent process
	name := fmt.Sprintf("non-existent-process-%d", time.Now().UnixNano())
	enableURL := fmt.Sprintf("%s/api/process/%s/enable", serverURL, name)

	client := &http.Client{Timeout: 30 * time.Second}
	enableReq, err := http.NewRequest("POST", enableURL, nil)
	if err != nil {
		t.Fatalf("Failed to create enable request: %v", err)
	}
	addAuthHeader(enableReq, getAPIKey(t))

	enableResp, err := client.Do(enableReq)
	if err != nil {
		t.Fatalf("Failed to enable process: %v", err)
	}
	defer enableResp.Body.Close()

	// Verify response status is 404 Not Found
	if enableResp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(enableResp.Body)
		t.Fatalf("Expected status code 404 for non-existent function, got %d. Response: %s", enableResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if enableResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", enableResp.Header.Get("Content-Type"))
	}

	// Parse error response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(enableResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}

// TestProcessEnable_NonProcessFunction_API tests enabling a non-process function
func TestProcessEnable_NonProcessFunction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy as regular function (not a process)
	name := fmt.Sprintf("test-api-process-enable-nonprocess-%d", time.Now().UnixNano())
	description := "API test regular function"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_NONPROCESS":"value1"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function as regular function (not a process)
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201 for deploy, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Try to enable process (should return 400 Bad Request)
	enableURL := fmt.Sprintf("%s/api/process/%s/enable", serverURL, name)
	enableReq, err := http.NewRequest("POST", enableURL, nil)
	if err != nil {
		t.Fatalf("Failed to create enable request: %v", err)
	}
	addAuthHeader(enableReq, getAPIKey(t))

	enableResp, err := client.Do(enableReq)
	if err != nil {
		t.Fatalf("Failed to enable process: %v", err)
	}
	defer enableResp.Body.Close()

	// Verify response status is 400 Bad Request
	if enableResp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(enableResp.Body)
		t.Fatalf("Expected status code 400 for non-process function, got %d. Response: %s", enableResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if enableResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", enableResp.Header.Get("Content-Type"))
	}

	// Parse error response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(enableResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}

// TestProcessEnable_Unauthorized_API tests authentication requirement
func TestProcessEnable_Unauthorized_API(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Try to enable process without authentication
	name := fmt.Sprintf("test-process-%d", time.Now().UnixNano())
	enableURL := fmt.Sprintf("%s/api/process/%s/enable", serverURL, name)

	client := &http.Client{Timeout: 30 * time.Second}
	enableReq, err := http.NewRequest("POST", enableURL, nil)
	if err != nil {
		t.Fatalf("Failed to create enable request: %v", err)
	}
	// Don't add auth header

	enableResp, err := client.Do(enableReq)
	if err != nil {
		t.Fatalf("Failed to enable process: %v", err)
	}
	defer enableResp.Body.Close()

	// Verify response status is 401 Unauthorized
	if enableResp.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(enableResp.Body)
		t.Fatalf("Expected status code 401 for unauthorized request, got %d. Response: %s", enableResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if enableResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", enableResp.Header.Get("Content-Type"))
	}

	// Parse error response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(enableResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}
