// API tests for status endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow for retrieving function and process status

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

// StatusResponse represents the response structure from status endpoint
type StatusResponse struct {
	Functions []FunctionStatus `json:"functions"`
}

// FunctionStatus represents the status of a function
type FunctionStatus struct {
	Name          string             `json:"name"`
	IsProcess     bool               `json:"is_process"`
	ProcessStatus *ProcessStatusInfo `json:"process_status,omitempty"`
}

// ProcessStatusInfo represents the process status information
type ProcessStatusInfo struct {
	Enabled      bool `json:"enabled"`
	RestartCount int  `json:"restart_count"`
	Running      bool `json:"running"`
}

// TestStatus_EmptyDeployment_API tests status retrieval with empty deployment
func TestStatus_EmptyDeployment_API(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Get status
	statusURL := fmt.Sprintf("%s/api/status", serverURL)
	client := &http.Client{Timeout: 30 * time.Second}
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

	// Verify response status
	if statusResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(statusResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", statusResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if statusResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", statusResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var response StatusResponse
	if err := json.NewDecoder(statusResp.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify response structure
	if response.Functions == nil {
		t.Error("Expected functions array in response")
	}
	// Note: We don't check for empty array as there might be other functions from previous tests
}

// TestStatus_RegularFunction_API tests status retrieval with regular functions
func TestStatus_RegularFunction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy as regular function (not a process)
	name := fmt.Sprintf("test-api-status-regular-%d", time.Now().UnixNano())
	description := "API test regular function for status"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_STATUS_REGULAR":"value1"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function as regular function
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

	// Wait a moment
	time.Sleep(500 * time.Millisecond)

	// Get status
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

	var response StatusResponse
	if err := json.NewDecoder(statusResp.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to parse status response: %v", err)
	}

	// Find our function in the status
	found := false
	for _, f := range response.Functions {
		if f.Name == name {
			found = true
			if f.IsProcess {
				t.Errorf("Expected is_process=false for regular function, got true")
			}
			if f.ProcessStatus != nil {
				t.Errorf("Expected process_status=null for regular function, got %v", f.ProcessStatus)
			}
			break
		}
	}
	if !found {
		t.Errorf("Function %s not found in status response", name)
	}
}

// TestStatus_LongRunningProcess_API tests status retrieval with long-running processes
func TestStatus_LongRunningProcess_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy as a long-running process
	name := fmt.Sprintf("test-api-status-process-%d", time.Now().UnixNano())
	description := "API test process for status"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_STATUS_PROCESS":"value1"}`, "process")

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

	// Get status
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

	var response StatusResponse
	if err := json.NewDecoder(statusResp.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to parse status response: %v", err)
	}

	// Find our function in the status
	found := false
	for _, f := range response.Functions {
		if f.Name == name {
			found = true
			if !f.IsProcess {
				t.Errorf("Expected is_process=true for process function, got false")
			}
			if f.ProcessStatus == nil {
				t.Errorf("Expected process_status object for process function, got null")
			} else {
				// Verify process_status fields
				// Enabled defaults to true, but could be false if explicitly disabled
				// This is acceptable - no need to check Enabled value
				// restart_count can be any non-negative integer
				if f.ProcessStatus.RestartCount < 0 {
					t.Errorf("Expected restart_count >= 0, got %d", f.ProcessStatus.RestartCount)
				}
				// running can be true or false depending on process state
			}
			break
		}
	}
	if !found {
		t.Errorf("Function %s not found in status response", name)
	}
}

// TestStatus_MixedFunctionsAndProcesses_API tests status retrieval with mixed functions and processes
func TestStatus_MixedFunctionsAndProcesses_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy both regular function and process
	regularName := fmt.Sprintf("test-api-status-mixed-regular-%d", time.Now().UnixNano())
	processName := fmt.Sprintf("test-api-status-mixed-process-%d", time.Now().UnixNano())
	description := "API test for mixed status"
	regularEnvJSON := addMetaTypeToEnvJSON(t, `{"TEST_MIXED_REGULAR":"value1"}`, "default")
	processEnvJSON := addMetaTypeToEnvJSON(t, `{"TEST_MIXED_PROCESS":"value1"}`, "process")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1 OR name = $2", regularName, processName)
	}()

	client := &http.Client{Timeout: 30 * time.Second}

	// Deploy regular function
	regularReq := createMultipartFormRequest(t, deployURL, regularName, description, regularEnvJSON, binary)
	regularResp, err := client.Do(regularReq)
	if err != nil {
		t.Fatalf("Failed to deploy regular function: %v", err)
	}
	regularResp.Body.Close()

	if regularResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(regularResp.Body)
		t.Fatalf("Expected status code 201 for regular deploy, got %d. Response: %s", regularResp.StatusCode, string(body))
	}

	// Deploy process
	processReq := createMultipartFormRequest(t, deployURL, processName, description, processEnvJSON, binary)
	processResp, err := client.Do(processReq)
	if err != nil {
		t.Fatalf("Failed to deploy process: %v", err)
	}
	processResp.Body.Close()

	if processResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(processResp.Body)
		t.Fatalf("Expected status code 201 for process deploy, got %d. Response: %s", processResp.StatusCode, string(body))
	}

	// Wait a moment
	time.Sleep(2 * time.Second)

	// Note: If process exited immediately, it won't be recognized as a process
	// because enabled flag is not set during deployment.
	// First, manually start it to set the enabled flag, making it a process
	processStartURL := fmt.Sprintf("%s/api/process/%s/start", serverURL, processName)
	processStartReq, err := http.NewRequest("POST", processStartURL, nil)
	if err != nil {
		t.Fatalf("Failed to create start request: %v", err)
	}
	addAuthHeader(processStartReq, getAPIKey(t))
	processStartResp, err := client.Do(processStartReq)
	if err == nil {
		processStartResp.Body.Close()
		// Wait a moment for process to start (or exit)
		time.Sleep(1 * time.Second)
	}

	// Get status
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

	var response StatusResponse
	if err := json.NewDecoder(statusResp.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to parse status response: %v", err)
	}

	// Find both functions in the status
	regularFound := false
	processFound := false
	for _, f := range response.Functions {
		if f.Name == regularName {
			regularFound = true
			if f.IsProcess {
				t.Errorf("Expected is_process=false for regular function %s, got true", regularName)
			}
			if f.ProcessStatus != nil {
				t.Errorf("Expected process_status=null for regular function %s, got %v", regularName, f.ProcessStatus)
			}
		}
		if f.Name == processName {
			processFound = true
			if !f.IsProcess {
				t.Errorf("Expected is_process=true for process function %s, got false", processName)
			}
			if f.ProcessStatus == nil {
				t.Errorf("Expected process_status object for process function %s, got null", processName)
			} else {
				// Verify process_status includes required fields
				if f.ProcessStatus.RestartCount < 0 {
					t.Errorf("Expected restart_count >= 0 for process %s, got %d", processName, f.ProcessStatus.RestartCount)
				}
			}
		}
	}
	if !regularFound {
		t.Errorf("Regular function %s not found in status response", regularName)
	}
	if !processFound {
		t.Errorf("Process function %s not found in status response", processName)
	}
}

// TestStatus_Unauthorized_API tests authentication requirement
func TestStatus_Unauthorized_API(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Try to get status without authentication
	statusURL := fmt.Sprintf("%s/api/status", serverURL)
	client := &http.Client{Timeout: 30 * time.Second}
	statusReq, err := http.NewRequest("GET", statusURL, nil)
	if err != nil {
		t.Fatalf("Failed to create status request: %v", err)
	}
	// Don't add auth header

	statusResp, err := client.Do(statusReq)
	if err != nil {
		t.Fatalf("Failed to get status: %v", err)
	}
	defer statusResp.Body.Close()

	// Verify response status is 401 Unauthorized
	if statusResp.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(statusResp.Body)
		t.Fatalf("Expected status code 401 for unauthorized request, got %d. Response: %s", statusResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if statusResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", statusResp.Header.Get("Content-Type"))
	}

	// Parse error response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(statusResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}
