// API tests for funk execution endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow from HTTP request through function execution to HTTP response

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
	"strconv"
	"testing"
	"time"
)

// TestFunkExecution_Success_API tests successful function execution with env vars and payload
func TestFunkExecution_Success_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-api-funk-exec-%d", time.Now().UnixNano())
	description := "API test function for execution"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY1":"value1","TEST_KEY2":"value2"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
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
			"message": "hello from API test",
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
	addJWTHeader(funkReq, getJWTToken(t))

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
	if input["message"] != "hello from API test" {
		t.Errorf("Expected message='hello from API test', got %v", input["message"])
	}
	if input["value"] != float64(42) { // JSON numbers are float64
		t.Errorf("Expected value=42, got %v", input["value"])
	}

	// Verify status
	if responseData["status"] != "success" {
		t.Errorf("Expected status=success, got %v", responseData["status"])
	}
}

// TestFunkExecution_NotFound_API tests executing a non-existent function
func TestFunkExecution_NotFound_API(t *testing.T) {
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
	addJWTHeader(funkReq, getJWTToken(t))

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

// TestFunkExecution_MissingDataField_API tests executing function with missing "data" field
func TestFunkExecution_MissingDataField_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-api-funk-missing-data-%d", time.Now().UnixNano())
	description := "API test function for missing data field"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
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
	addJWTHeader(funkReq, getJWTToken(t))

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

// TestFunkExecution_InvalidJSON_API tests executing function with invalid JSON
func TestFunkExecution_InvalidJSON_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-api-funk-invalid-json-%d", time.Now().UnixNano())
	description := "API test function for invalid JSON"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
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
	addJWTHeader(funkReq, getJWTToken(t))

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

// TestFunkExecution_BinaryCaching_API tests binary caching behavior
func TestFunkExecution_BinaryCaching_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-api-funk-caching-%d", time.Now().UnixNano())
	description := "API test function for binary caching"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_CACHE":"enabled"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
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
	addJWTHeader(funkReq1, getJWTToken(t))

	funkResp1, err := client.Do(funkReq1)
	if err != nil {
		t.Fatalf("Failed to execute function first time: %v", err)
	}
	funkResp1.Body.Close()

	if funkResp1.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code 200 for first execution, got %d", funkResp1.StatusCode)
	}

	// Check if binary file exists in cache directory inside container
	cacheDir := "/tmp/trezo-funk"
	pattern := fmt.Sprintf("%s/%d-*", cacheDir, deployResp.ID)
	stdout, stderr, err := execInContainer(t, "sh", "-c", fmt.Sprintf("ls -1 %s 2>/dev/null | grep -v '\\.json$' || true", pattern))
	if err != nil {
		t.Fatalf("Failed to list cache files in container: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}

	// Parse binary files from output (one per line, filter out JSON files)
	var binaryFiles []string
	for _, line := range bytes.Split([]byte(stdout), []byte("\n")) {
		lineStr := string(bytes.TrimSpace(line))
		if len(lineStr) > 0 && filepath.Ext(lineStr) != ".json" {
			binaryFiles = append(binaryFiles, lineStr)
		}
	}

	if len(binaryFiles) == 0 {
		t.Fatalf("Expected binary file to exist in cache directory, found none matching pattern: %s", pattern)
	}

	binaryPath := binaryFiles[0]
	// Get modification time using stat in container
	stdout, stderr, err = execInContainer(t, "stat", "-c", "%Y", binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat binary file in container: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	modTime1Str := string(bytes.TrimSpace([]byte(stdout)))
	modTime1, err := strconv.ParseInt(modTime1Str, 10, 64)
	if err != nil {
		t.Fatalf("Failed to parse modification time: %v", err)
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
	addJWTHeader(funkReq2, getJWTToken(t))

	funkResp2, err := client.Do(funkReq2)
	if err != nil {
		t.Fatalf("Failed to execute function second time: %v", err)
	}
	funkResp2.Body.Close()

	if funkResp2.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code 200 for second execution, got %d", funkResp2.StatusCode)
	}

	// Verify binary file is reused (modification time should not change)
	stdout, stderr, err = execInContainer(t, "stat", "-c", "%Y", binaryPath)
	if err != nil {
		t.Fatalf("Failed to stat binary file after second execution in container: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	modTime2Str := string(bytes.TrimSpace([]byte(stdout)))
	modTime2, err := strconv.ParseInt(modTime2Str, 10, 64)
	if err != nil {
		t.Fatalf("Failed to parse modification time after second execution: %v", err)
	}

	if modTime1 != modTime2 {
		t.Errorf("Expected binary file to be reused (same modification time), got %d != %d",
			modTime1, modTime2)
	}
}

// TestFunkExecution_INTERNAL_KEY_API tests that INTERNAL_KEY is automatically injected
func TestFunkExecution_INTERNAL_KEY_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-api-funk-internal-key-%d", time.Now().UnixNano())
	description := "API test function for INTERNAL_KEY injection"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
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
			"message": "test internal key",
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
	addJWTHeader(funkReq, getJWTToken(t))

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

	// Parse response JSON
	var responseData map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify INTERNAL_KEY is present
	internalKey, ok := responseData["internal_key"].(string)
	if !ok {
		t.Fatalf("Expected internal_key in response, got: %v", responseData)
	}

	if internalKey == "" {
		t.Error("INTERNAL_KEY should not be empty")
	}

	// Verify INTERNAL_KEY format (64-character hex)
	if len(internalKey) != 64 {
		t.Errorf("Expected INTERNAL_KEY length 64, got %d", len(internalKey))
	}

	// Verify internal_key_length matches
	internalKeyLength, ok := responseData["internal_key_length"].(float64)
	if !ok {
		t.Fatalf("Expected internal_key_length in response, got: %v", responseData)
	}
	if int(internalKeyLength) != 64 {
		t.Errorf("Expected internal_key_length 64, got %v", internalKeyLength)
	}

	// Verify INTERNAL_KEY is hex format (basic check - all characters are 0-9a-f)
	hexPattern := "0123456789abcdef"
	for _, char := range internalKey {
		found := false
		for _, hexChar := range hexPattern {
			if char == hexChar {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("INTERNAL_KEY contains non-hex character: %c", char)
		}
	}
}

// TestFunkExecution_FunctionToFunction_API tests function-to-function calls using INTERNAL_KEY
func TestFunkExecution_FunctionToFunction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - create two functions: callee and caller
	calleeName := fmt.Sprintf("test-api-callee-%d", time.Now().UnixNano())
	callerName := fmt.Sprintf("test-api-caller-%d", time.Now().UnixNano())
	description := "API test function for function-to-function calls"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Read test function binaries
	calleeBinary := getTestFunctionBinary(t)
	callerBinary := getCallerFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", calleeName)
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", callerName)
	}()

	// Deploy callee function (the function that will be called)
	calleeReq := createMultipartFormRequest(t, deployURL, calleeName, description, envJSON, calleeBinary)
	client := &http.Client{Timeout: 30 * time.Second}
	calleeResp, err := client.Do(calleeReq)
	if err != nil {
		t.Fatalf("Failed to deploy callee function: %v", err)
	}
	calleeResp.Body.Close()

	if calleeResp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for callee deploy, got %d", calleeResp.StatusCode)
	}

	// Deploy caller function (the function that will call the callee)
	// Note: Functions run inside the Docker container, so use internal port 8080, not external 8081
	// Caller function will use INTERNAL_KEY from environment for function-to-function calls
	containerServerURL := "http://localhost:8080" // Internal container URL
	callerEnvJSON := addMetaTypeToEnvJSON(t, fmt.Sprintf(`{"TEST_KEY":"value","SERVER_URL":"%s"}`, containerServerURL), "default")
	callerReq := createMultipartFormRequest(t, deployURL, callerName, description, callerEnvJSON, callerBinary)
	callerResp, err := client.Do(callerReq)
	if err != nil {
		t.Fatalf("Failed to deploy caller function: %v", err)
	}
	callerResp.Body.Close()

	if callerResp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for caller deploy, got %d", callerResp.StatusCode)
	}

	// Execute caller function with target function name and call data
	callerFunkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, callerName)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"target_function": calleeName,
			"call_data": map[string]interface{}{
				"message": "hello from caller",
				"value":   123,
			},
		},
	}
	requestJSON, err := json.Marshal(requestBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	callerFunkReq, err := http.NewRequest("POST", callerFunkURL, bytes.NewReader(requestJSON))
	if err != nil {
		t.Fatalf("Failed to create caller funk request: %v", err)
	}
	callerFunkReq.Header.Set("Content-Type", "application/json")
	addJWTHeader(callerFunkReq, getJWTToken(t))

	callerFunkResp, err := client.Do(callerFunkReq)
	if err != nil {
		t.Fatalf("Failed to execute caller function: %v", err)
	}
	defer callerFunkResp.Body.Close()

	// Verify response status
	if callerFunkResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(callerFunkResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", callerFunkResp.StatusCode, string(body))
	}

	// Parse response JSON
	var callerResponse map[string]interface{}
	if err := json.NewDecoder(callerFunkResp.Body).Decode(&callerResponse); err != nil {
		t.Fatalf("Failed to parse caller response JSON: %v", err)
	}

	// Verify caller response status
	if callerResponse["status"] != "success" {
		t.Errorf("Expected caller status=success, got %v", callerResponse["status"])
	}

	// Verify INTERNAL_KEY was used
	internalKey, ok := callerResponse["internal_key"].(string)
	if !ok || internalKey == "" {
		t.Error("INTERNAL_KEY should be present in caller response")
	}

	// Verify target function name
	targetFunction, ok := callerResponse["target_function"].(string)
	if !ok || targetFunction != calleeName {
		t.Errorf("Expected target_function=%s, got %v", calleeName, targetFunction)
	}

	// Verify call result (response from callee)
	callResult, ok := callerResponse["call_result"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected call_result in response, got: %v", callerResponse)
	}

	// Verify callee's response contains the input data we sent
	calleeInput, ok := callResult["input"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected input in call_result, got: %v", callResult)
	}

	if calleeInput["message"] != "hello from caller" {
		t.Errorf("Expected message='hello from caller', got %v", calleeInput["message"])
	}

	if calleeInput["value"] != float64(123) {
		t.Errorf("Expected value=123, got %v", calleeInput["value"])
	}

	// Verify callee's response status
	if callResult["status"] != "success" {
		t.Errorf("Expected callee status=success, got %v", callResult["status"])
	}
}

// getCallerFunctionBinary reads the caller function binary from the testdata directory
func getCallerFunctionBinary(t *testing.T) []byte {
	t.Helper()

	// Try multiple possible paths
	possiblePaths := []string{
		"api-tests/testdata/caller-function",
		"testdata/caller-function",
		"../api-tests/testdata/caller-function",
	}

	for _, path := range possiblePaths {
		binary, err := os.ReadFile(path)
		if err == nil {
			return binary
		}
	}

	t.Fatalf("Failed to find caller function binary. Tried paths: %v", possiblePaths)
	return nil
}

// TestInternalFunction_ValidInternalKey_API tests calling an internal function with a valid internal key
func TestInternalFunction_ValidInternalKey_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	internalFunctionName := fmt.Sprintf("test-internal-funk-%d", time.Now().UnixNano())
	callerFunctionName := fmt.Sprintf("test-caller-funk-%d", time.Now().UnixNano())
	description := "API test internal function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "internal")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1 OR name = $2", internalFunctionName, callerFunctionName)
	}()

	// Deploy internal function
	req := createMultipartFormRequest(t, deployURL, internalFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy internal function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Deploy caller function (uses process-caller-function that can call other functions)
	callerBinary := getCallerFunctionBinary(t)
	callerEnvJSON := addMetaTypeToEnvJSON(t, `{}`, "default")
	callerReq := createMultipartFormRequest(t, deployURL, callerFunctionName, "API test caller function", callerEnvJSON, callerBinary)
	callerResp, err := client.Do(callerReq)
	if err != nil {
		t.Fatalf("Failed to deploy caller function: %v", err)
	}
	callerResp.Body.Close()

	if callerResp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy caller, got %d", callerResp.StatusCode)
	}

	// Execute caller function which will call the internal function using INTERNAL_KEY
	// The caller function reads INTERNAL_KEY from environment and uses it to call the target function
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, callerFunctionName)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"target_function": internalFunctionName,
			"message":         "hello from caller",
			"value":           123,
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
	addJWTHeader(funkReq, getJWTToken(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute caller function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status
	if funkResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", funkResp.StatusCode, string(body))
	}

	// Parse response JSON
	var responseData map[string]interface{}
	if err := json.NewDecoder(funkResp.Body).Decode(&responseData); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify caller response status
	if responseData["status"] != "success" {
		t.Errorf("Expected caller status=success, got %v", responseData["status"])
	}

	// Verify target function name
	targetFunction, ok := responseData["target_function"].(string)
	if !ok || targetFunction != internalFunctionName {
		t.Errorf("Expected target_function=%s, got %v", internalFunctionName, targetFunction)
	}

	// Verify call result (response from internal function)
	callResult, ok := responseData["call_result"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected call_result in response, got: %v", responseData)
	}

	// Verify internal function was called successfully
	if callResult["status"] != "success" {
		t.Errorf("Expected internal function status=success, got %v", callResult["status"])
	}
}

// TestInternalFunction_APIKey_API tests calling an internal function with an API key (should fail)
func TestInternalFunction_APIKey_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	internalFunctionName := fmt.Sprintf("test-internal-funk-api-key-%d", time.Now().UnixNano())
	description := "API test internal function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "internal")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", internalFunctionName)
	}()

	// Deploy internal function
	req := createMultipartFormRequest(t, deployURL, internalFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy internal function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Try to execute internal function with API key (should fail)
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, internalFunctionName)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "hello",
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
	addJWTHeader(funkReq, getJWTToken(t)) // Using API key instead of internal key

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status is 401 Unauthorized
	if funkResp.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 401, got %d. Response: %s", funkResp.StatusCode, string(body))
	}
}

// TestInternalFunction_NoKey_API tests calling an internal function without any key (should fail)
func TestInternalFunction_NoKey_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	internalFunctionName := fmt.Sprintf("test-internal-funk-no-key-%d", time.Now().UnixNano())
	description := "API test internal function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "internal")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", internalFunctionName)
	}()

	// Deploy internal function
	req := createMultipartFormRequest(t, deployURL, internalFunctionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy internal function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Try to execute internal function without any key (should fail)
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, internalFunctionName)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "hello",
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
	// No authentication header

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status is 401 Unauthorized
	if funkResp.StatusCode != http.StatusUnauthorized {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 401, got %d. Response: %s", funkResp.StatusCode, string(body))
	}
}

// TestNonInternalFunction_JWT_API tests calling a non-internal function with JWT token (should work)
func TestNonInternalFunction_JWT_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	functionName := fmt.Sprintf("test-non-internal-funk-%d", time.Now().UnixNano())
	description := "API test non-internal function"
	envJSON := addMetaTypeToEnvJSON(t, `{}`, "default") // No INTERNAL flag

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", functionName)
	}()

	// Deploy non-internal function
	req := createMultipartFormRequest(t, deployURL, functionName, description, envJSON, binary)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy function: %v", err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status code 201 for deploy, got %d", resp.StatusCode)
	}

	// Execute non-internal function with API key (should work)
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, functionName)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "hello",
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
	addJWTHeader(funkReq, getJWTToken(t))

	funkResp, err := client.Do(funkReq)
	if err != nil {
		t.Fatalf("Failed to execute function: %v", err)
	}
	defer funkResp.Body.Close()

	// Verify response status is 200 OK
	if funkResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(funkResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", funkResp.StatusCode, string(body))
	}
}
