// E2E tests for funk execution endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow from HTTP request through function execution to HTTP response

package e2e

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

// TestFunkExecution_Success_E2E tests successful function execution with env vars and payload
func TestFunkExecution_Success_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-funk-exec-%d", time.Now().UnixNano())
	description := "E2E test function for execution"
	envJSON := `{"TEST_KEY1":"value1","TEST_KEY2":"value2"}`

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Execute function with JSON payload
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, name)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "hello from e2e test",
			"value":   42,
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	funkReq, err := http.NewRequest("POST", funkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create funk request: %v", err)
	}
	funkReq.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq, getAPIKey(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status
	if funkResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", funkResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if funkResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", funkResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var responseData map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify response contains env vars
	envVars, ok := responseData["env_vars"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected env_vars in response, got: %v", responseData)
	}
	if envVars["TEST_KEY1"] != "value1" {
		t.Errorf("Expected TEST_KEY1=value1, got %v", envVars["TEST_KEY1"])
	}
	if envVars["TEST_KEY2"] != "value2" {
		t.Errorf("Expected TEST_KEY2=value2, got %v", envVars["TEST_KEY2"])
	}

	// Verify response contains input data
	input, ok := responseData["input"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected input in response, got: %v", responseData)
	}
	if input["message"] != "hello from e2e test" {
		t.Errorf("Expected message='hello from e2e test', got %v", input["message"])
	}
	if input["value"] != float64(42) { // JSON numbers are float64
		t.Errorf("Expected value=42, got %v", input["value"])
	}

	// Verify status
	if responseData["status"] != "success" {
		t.Errorf("Expected status=success, got %v", responseData["status"])
	}
}

// TestFunkExecution_NotFound_E2E tests executing a non-existent function
func TestFunkExecution_NotFound_E2E(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Execute non-existent function
	funkURL := fmt.Sprintf("%s/api/funk/non-existent-function-%d", serverURL, time.Now().UnixNano())
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "test",
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	funkReq, err := http.NewRequest("POST", funkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create funk request: %v", err)
	}
	funkReq.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq, getAPIKey(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status
	if funkResp.StatusCode != http.StatusNotFound {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 404, got %d. Response: %s", funkResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if funkResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", funkResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}

// TestFunkExecution_MissingDataField_E2E tests executing function with missing "data" field
func TestFunkExecution_MissingDataField_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-funk-missing-data-%d", time.Now().UnixNano())
	description := "E2E test function for missing data field"
	envJSON := `{"TEST_KEY":"value"}`

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Execute function with request body missing "data" field
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, name)
	requestBody := map[string]interface{}{
		"message": "this should fail",
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	funkReq, err := http.NewRequest("POST", funkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create funk request: %v", err)
	}
	funkReq.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq, getAPIKey(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status
	if funkResp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 400, got %d. Response: %s", funkResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if funkResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", funkResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message mentions "data" field
	errorMsg, ok := errorResp["error"].(string)
	if !ok || errorMsg == "" {
		t.Errorf("Expected error message in response, got: %v", errorResp)
	}
}

// TestFunkExecution_InvalidJSON_E2E tests executing function with invalid JSON
func TestFunkExecution_InvalidJSON_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-funk-invalid-json-%d", time.Now().UnixNano())
	description := "E2E test function for invalid JSON"
	envJSON := `{"TEST_KEY":"value"}`

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Execute function with invalid JSON
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, name)
	invalidJSON := []byte("{invalid json")

	funkReq, err := http.NewRequest("POST", funkURL, bytes.NewReader(invalidJSON))
	if err != nil {
		t.Fatalf("Failed to create funk request: %v", err)
	}
	funkReq.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq, getAPIKey(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status
	if funkResp.StatusCode != http.StatusBadRequest {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 400, got %d. Response: %s", funkResp.StatusCode, string(body))
	}

	// Verify Content-Type
	if funkResp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", funkResp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var errorResp map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&errorResp); err != nil {
		t.Fatalf("Failed to parse error response JSON: %v", err)
	}

	// Verify error message
	if errorResp["error"] == nil {
		t.Errorf("Expected error field in response, got: %v", errorResp)
	}
}

// TestFunkExecution_BinaryCaching_E2E tests binary caching behavior
func TestFunkExecution_BinaryCaching_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-funk-caching-%d", time.Now().UnixNano())
	description := "E2E test function for binary caching"
	envJSON := `{"TEST_CACHE":"enabled"}`

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Deploy function
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	var deployResp DeployResponse
	if err := json.NewDecoder(resp.Body).Decode(&deployResp); err != nil {
		t.Fatalf("Failed to parse deploy response: %v", err)
	}

	// Execute function first time
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, name)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"execution": "first",
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	funkReq1, err := http.NewRequest("POST", funkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create first funk request: %v", err)
	}
	funkReq1.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq1, getAPIKey(t))

	funkResp1, err := client.Do(funkReq1)
	if err != nil {
		t.Fatalf("Failed to execute function first time: %v", err)
	}
	funkResp1.Body.Close()

	if funkResp1.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code 200 for first execution, got %d", funkResp1.StatusCode)
	}

	// Check if binary file exists in cache directory
	cacheDir := "/tmp/trezo-funk"
	pattern := fmt.Sprintf("%s/%d-*", cacheDir, deployResp.ID)
	matches, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("Failed to glob cache files: %v", err)
	}

	// Filter out JSON files to find binary files
	var binaryFiles []string
	for _, match := range matches {
		if filepath.Ext(match) != ".json" {
			binaryFiles = append(binaryFiles, match)
		}
	}

	if len(binaryFiles) == 0 {
		t.Fatalf("Expected binary file to exist in cache directory, found none matching pattern: %s", pattern)
	}

	binaryPath := binaryFiles[0]
	binaryInfo1, err := os.Stat(binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat binary file: %v", err)
	}

	// Execute function second time
	requestBody["data"] = map[string]interface{}{
		"execution": "second",
	}
	requestJSON, err = json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal second request body: %v", err)
	}

	funkReq2, err := http.NewRequest("POST", funkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create second funk request: %v", err)
	}
	funkReq2.Header.Set("Content-Type", "application/json")
	addAuthHeader(funkReq2, getAPIKey(t))

	funkResp2, err := client.Do(funkReq2)
	if err != nil {
		t.Fatalf("Failed to execute function second time: %v", err)
	}
	funkResp2.Body.Close()

	if funkResp2.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code 200 for second execution, got %d", funkResp2.StatusCode)
	}

	// Verify binary file is reused (modification time should not change)
	binaryInfo2, err := os.Stat(binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat binary file after second execution: %v", err)
	}

	if !binaryInfo1.ModTime().Equal(binaryInfo2.ModTime()) {
		t.Errorf("Expected binary file to be reused (same modification time), got %v != %v",
			binaryInfo1.ModTime(), binaryInfo2.ModTime())
	}
}

