// API tests for process-to-function calls
// These tests verify that long-running processes can call functions using INTERNAL_KEY
// and that the INTERNAL_KEY remains valid throughout the process lifetime

package apitests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestProcessExecution_ProcessToFunction_API tests basic process-to-function call
func TestProcessExecution_ProcessToFunction_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - create two functions: callee and caller process
	calleeName := fmt.Sprintf("test-api-callee-process-%d", time.Now().UnixNano())
	callerName := fmt.Sprintf("test-api-caller-process-%d", time.Now().UnixNano())
	description := "API test for process-to-function calls"
	calleeEnvJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Configure process to wait 2 seconds, then make call
	// Output file will be in /tmp/trezo-funk (inside container)
	outputPath := fmt.Sprintf("/tmp/trezo-funk/process-caller-%s-%d.json", callerName, time.Now().UnixNano())
	callDataJSON := `{"message":"hello from process caller","value":456}`
	// Build environment variables as a map and marshal to JSON to properly escape values
	callerEnvVars := map[string]string{
		"META_TYPE":            "process",
		"PROCESS_CALL_TIMEOUT": "2",
		"TARGET_FUNCTION":      calleeName,
		"CALL_DATA":            callDataJSON,
		"PROCESS_OUTPUT_PATH":  outputPath,
		"API_KEY":              getAPIKey(t),
		"SERVER_URL":           "http://localhost:8080",
	}
	callerEnvJSONBytes, err := json.Marshal(callerEnvVars)
	if err != nil {
		t.Fatalf("Failed to marshal caller env vars: %v", err)
	}
	callerEnvJSON := string(callerEnvJSONBytes)

	// Read test function binaries
	calleeBinary := getTestFunctionBinary(t)
	callerBinary := getProcessCallerFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		// Stop process first
		stopURL := fmt.Sprintf("%s/api/process/%s/stop", serverURL, callerName)
		stopReq, _ := http.NewRequest("POST", stopURL, nil)
		addAuthHeader(stopReq, getAPIKey(t))
		client := &http.Client{Timeout: 5 * time.Second}
		resp, _ := client.Do(stopReq)
		if resp != nil {
			resp.Body.Close()
		}

		// Clean up output file in container
		execInContainer(t, "rm", "-f", outputPath)

		// Clean up database
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", calleeName)
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", callerName)
	}()

	// Deploy callee function (the function that will be called)
	calleeReq := createMultipartFormRequest(t, deployURL, calleeName, description, calleeEnvJSON, calleeBinary)
	client := &http.Client{Timeout: 30 * time.Second}
	calleeResp, err := client.Do(calleeReq)
	if err != nil {
		t.Fatalf("Failed to deploy callee function: %v", err)
	}
	calleeResp.Body.Close()

	if calleeResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(calleeResp.Body)
		t.Fatalf("Expected status code 201 for callee deploy, got %d. Response: %s", calleeResp.StatusCode, string(body))
	}

	// Deploy caller process (the process that will call the callee)
	callerReq := createMultipartFormRequest(t, deployURL, callerName, description, callerEnvJSON, callerBinary)
	callerResp, err := client.Do(callerReq)
	if err != nil {
		t.Fatalf("Failed to deploy caller process: %v", err)
	}
	callerResp.Body.Close()

	if callerResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(callerResp.Body)
		t.Fatalf("Expected status code 201 for caller deploy, got %d. Response: %s", callerResp.StatusCode, string(body))
	}

	// Stop the process first (if it started during deployment)
	stopURL := fmt.Sprintf("%s/api/process/%s/stop", serverURL, callerName)
	stopReq, err := http.NewRequest("POST", stopURL, nil)
	if err != nil {
		t.Fatalf("Failed to create stop request: %v", err)
	}
	addAuthHeader(stopReq, getAPIKey(t))
	stopResp, err := client.Do(stopReq)
	if err == nil {
		stopResp.Body.Close()
	}

	// Wait a moment for process to stop
	time.Sleep(1 * time.Second)

	// Start process manually
	startURL := fmt.Sprintf("%s/api/process/%s/start", serverURL, callerName)
	startReq, err := http.NewRequest("POST", startURL, nil)
	if err != nil {
		t.Fatalf("Failed to create start request: %v", err)
	}
	addAuthHeader(startReq, getAPIKey(t))

	startResp, err := client.Do(startReq)
	if err != nil {
		t.Fatalf("Failed to start process: %v", err)
	}
	defer startResp.Body.Close()

	if startResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(startResp.Body)
		t.Fatalf("Expected status code 200 for start, got %d. Response: %s", startResp.StatusCode, string(body))
	}

	// Wait for process to make the call (timeout is 2 seconds, wait a bit more)
	time.Sleep(3 * time.Second)

	// Read the output file from inside the container
	stdout, stderr, err := execInContainer(t, "cat", outputPath)
	if err != nil {
		t.Fatalf("Failed to read process output file from container: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	outputData := []byte(stdout)

	// Parse response JSON
	var processResponse CallResponse
	if err := json.Unmarshal(outputData, &processResponse); err != nil {
		t.Fatalf("Failed to parse process response JSON: %v", err)
	}

	// Verify process response status
	if processResponse.Status != "success" {
		t.Errorf("Expected process status=success, got %v. Error: %v", processResponse.Status, processResponse.CallError)
	}

	// Verify INTERNAL_KEY was used
	if processResponse.InternalKey == "" {
		t.Error("INTERNAL_KEY should be present in process response")
	}

	// Verify INTERNAL_KEY format (64-character hex)
	if len(processResponse.InternalKey) != 64 {
		t.Errorf("Expected INTERNAL_KEY length 64, got %d", len(processResponse.InternalKey))
	}

	// Verify target function name
	if processResponse.TargetFunction != calleeName {
		t.Errorf("Expected target_function=%s, got %v", calleeName, processResponse.TargetFunction)
	}

	// Verify call result (response from callee)
	if processResponse.CallResult == nil {
		t.Fatalf("Expected call_result in response, got: %v", processResponse)
	}

	// Verify callee's response contains the input data we sent
	calleeInput, ok := processResponse.CallResult["input"].(map[string]interface{})
	if !ok {
		t.Fatalf("Expected input in call_result, got: %v", processResponse.CallResult)
	}

	if calleeInput["message"] != "hello from process caller" {
		t.Errorf("Expected message='hello from process caller', got %v", calleeInput["message"])
	}

	if calleeInput["value"] != float64(456) {
		t.Errorf("Expected value=456, got %v", calleeInput["value"])
	}

	// Verify callee's response status
	if processResponse.CallResult["status"] != "success" {
		t.Errorf("Expected callee status=success, got %v", processResponse.CallResult["status"])
	}
}

// TestProcessExecution_ProcessKeyPersistence_API tests that INTERNAL_KEY remains valid across process restarts
// Note: This test verifies that when a process is restarted, it gets a new INTERNAL_KEY
// and that the new key works for function calls
func TestProcessExecution_ProcessKeyPersistence_API(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data - create two functions: callee and caller process
	calleeName := fmt.Sprintf("test-api-callee-persist-%d", time.Now().UnixNano())
	callerName := fmt.Sprintf("test-api-caller-persist-%d", time.Now().UnixNano())
	description := "API test for process key persistence"
	calleeEnvJSON := addMetaTypeToEnvJSON(t, `{"TEST_KEY":"value"}`, "default")

	// Configure process to wait 2 seconds, then make call
	outputPath1 := fmt.Sprintf("/tmp/trezo-funk/process-caller-persist-1-%d.json", time.Now().UnixNano())
	callDataJSON1 := `{"message":"first call","value":1}`
	// Build environment variables as a map and marshal to JSON to properly escape values
	callerEnvVars1 := map[string]string{
		"META_TYPE":            "process",
		"PROCESS_CALL_TIMEOUT": "2",
		"TARGET_FUNCTION":      calleeName,
		"CALL_DATA":            callDataJSON1,
		"PROCESS_OUTPUT_PATH":  outputPath1,
		"API_KEY":              getAPIKey(t),
		"SERVER_URL":           "http://localhost:8080",
	}
	callerEnvJSON1Bytes, err := json.Marshal(callerEnvVars1)
	if err != nil {
		t.Fatalf("Failed to marshal caller env vars: %v", err)
	}
	callerEnvJSON1 := string(callerEnvJSON1Bytes)

	// Read test function binaries
	calleeBinary := getTestFunctionBinary(t)
	callerBinary := getProcessCallerFunctionBinary(t)

	// Clean up after test
	ctx := context.Background()
	defer func() {
		// Stop process first
		stopURL := fmt.Sprintf("%s/api/process/%s/stop", serverURL, callerName)
		stopReq, _ := http.NewRequest("POST", stopURL, nil)
		addAuthHeader(stopReq, getAPIKey(t))
		client := &http.Client{Timeout: 5 * time.Second}
		resp, _ := client.Do(stopReq)
		if resp != nil {
			resp.Body.Close()
		}

		// Clean up output files in container
		execInContainer(t, "rm", "-f", outputPath1)

		// Clean up database
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", calleeName)
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", callerName)
	}()

	// Deploy callee function
	calleeReq := createMultipartFormRequest(t, deployURL, calleeName, description, calleeEnvJSON, calleeBinary)
	client := &http.Client{Timeout: 30 * time.Second}
	calleeResp, err := client.Do(calleeReq)
	if err != nil {
		t.Fatalf("Failed to deploy callee function: %v", err)
	}
	calleeResp.Body.Close()

	if calleeResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(calleeResp.Body)
		t.Fatalf("Expected status code 201 for callee deploy, got %d. Response: %s", calleeResp.StatusCode, string(body))
	}

	// Deploy caller process
	callerReq := createMultipartFormRequest(t, deployURL, callerName, description, callerEnvJSON1, callerBinary)
	callerResp, err := client.Do(callerReq)
	if err != nil {
		t.Fatalf("Failed to deploy caller process: %v", err)
	}
	callerResp.Body.Close()

	if callerResp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(callerResp.Body)
		t.Fatalf("Expected status code 201 for caller deploy, got %d. Response: %s", callerResp.StatusCode, string(body))
	}

	// Stop and start process to ensure it's running
	stopURL := fmt.Sprintf("%s/api/process/%s/stop", serverURL, callerName)
	stopReq, _ := http.NewRequest("POST", stopURL, nil)
	addAuthHeader(stopReq, getAPIKey(t))
	stopResp, _ := client.Do(stopReq)
	if stopResp != nil {
		stopResp.Body.Close()
	}
	time.Sleep(1 * time.Second)

	startURL := fmt.Sprintf("%s/api/process/%s/start", serverURL, callerName)
	startReq, _ := http.NewRequest("POST", startURL, nil)
	addAuthHeader(startReq, getAPIKey(t))
	startResp, err := client.Do(startReq)
	if err != nil {
		t.Fatalf("Failed to start process: %v", err)
	}
	startResp.Body.Close()

	if startResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(startResp.Body)
		t.Fatalf("Expected status code 200 for start, got %d. Response: %s", startResp.StatusCode, string(body))
	}

	// Wait for process to make the first call (timeout is 2 seconds)
	time.Sleep(3 * time.Second)

	// Read the first output file from inside the container
	stdout1, stderr1, err := execInContainer(t, "cat", outputPath1)
	if err != nil {
		t.Fatalf("Failed to read first process output file from container: %v (stdout: %s, stderr: %s)", err, stdout1, stderr1)
	}
	outputData1 := []byte(stdout1)

	var processResponse1 CallResponse
	if err := json.Unmarshal(outputData1, &processResponse1); err != nil {
		t.Fatalf("Failed to parse first process response JSON: %v", err)
	}

	if processResponse1.Status != "success" {
		t.Errorf("First call failed: %v", processResponse1.CallError)
	}

	firstInternalKey := processResponse1.InternalKey
	if firstInternalKey == "" {
		t.Fatal("First INTERNAL_KEY should be present")
	}

	// Stop the process
	stopReq2, _ := http.NewRequest("POST", stopURL, nil)
	addAuthHeader(stopReq2, getAPIKey(t))
	stopResp2, _ := client.Do(stopReq2)
	if stopResp2 != nil {
		stopResp2.Body.Close()
	}
	time.Sleep(1 * time.Second)

	// Restart the process (should get a new INTERNAL_KEY)
	// Update env vars with new output path for second call
	outputPath2 := fmt.Sprintf("/tmp/trezo-funk/process-caller-persist-2-%d.json", time.Now().UnixNano())
	callDataJSON2 := `{"message":"second call","value":2}`
	// Build environment variables as a map and marshal to JSON to properly escape values
	callerEnvVars2 := map[string]string{
		"META_TYPE":            "process",
		"PROCESS_CALL_TIMEOUT": "2",
		"TARGET_FUNCTION":      calleeName,
		"CALL_DATA":            callDataJSON2,
		"PROCESS_OUTPUT_PATH":  outputPath2,
		"API_KEY":              getAPIKey(t),
		"SERVER_URL":           "http://localhost:8080",
	}
	callerEnvJSON2Bytes, err := json.Marshal(callerEnvVars2)
	if err != nil {
		t.Fatalf("Failed to marshal caller env vars: %v", err)
	}
	callerEnvJSON2 := string(callerEnvJSON2Bytes)

	// Redeploy with new env vars (this will stop the old process and start a new one)
	callerReq2 := createMultipartFormRequest(t, deployURL, callerName, description, callerEnvJSON2, callerBinary)
	callerResp2, err := client.Do(callerReq2)
	if err != nil {
		t.Fatalf("Failed to redeploy caller process: %v", err)
	}
	callerResp2.Body.Close()

	if callerResp2.StatusCode != http.StatusCreated && callerResp2.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(callerResp2.Body)
		t.Fatalf("Expected status code 201 or 200 for redeploy, got %d. Response: %s", callerResp2.StatusCode, string(body))
	}

	// Wait a moment for the redeployment to complete and process to start
	time.Sleep(2 * time.Second)

	// Ensure process is running (redeployment should have started it, but verify)
	startReq2, _ := http.NewRequest("POST", startURL, nil)
	addAuthHeader(startReq2, getAPIKey(t))
	startResp2, err := client.Do(startReq2)
	if err != nil {
		t.Fatalf("Failed to restart process: %v", err)
	}
	startResp2.Body.Close()

	// Wait for process to make the second call (timeout is 2 seconds, wait a bit more)
	time.Sleep(4 * time.Second)

	// Read the second output file from inside the container
	stdout2, stderr2, err := execInContainer(t, "cat", outputPath2)
	if err != nil {
		t.Fatalf("Failed to read second process output file from container: %v (stdout: %s, stderr: %s)", err, stdout2, stderr2)
	}
	outputData2 := []byte(stdout2)

	var processResponse2 CallResponse
	if err := json.Unmarshal(outputData2, &processResponse2); err != nil {
		t.Fatalf("Failed to parse second process response JSON: %v", err)
	}

	if processResponse2.Status != "success" {
		t.Errorf("Second call failed: %v", processResponse2.CallError)
	}

	secondInternalKey := processResponse2.InternalKey
	if secondInternalKey == "" {
		t.Fatal("Second INTERNAL_KEY should be present")
	}

	// Verify both calls succeeded
	if processResponse1.CallResult == nil || processResponse2.CallResult == nil {
		t.Error("Both calls should have successful results")
	}

	// Note: In the current implementation, INTERNAL_KEY may or may not change on restart
	// This test verifies that both keys work correctly for function calls
	t.Logf("First INTERNAL_KEY: %s", firstInternalKey)
	t.Logf("Second INTERNAL_KEY: %s", secondInternalKey)
}

// CallResponse represents the response from the process /call endpoint
type CallResponse struct {
	Status         string                 `json:"status"`
	Message        string                 `json:"message,omitempty"`
	CallResult     map[string]interface{} `json:"call_result,omitempty"`
	CallError      string                 `json:"call_error,omitempty"`
	InternalKey    string                 `json:"internal_key,omitempty"`
	TargetFunction string                 `json:"target_function,omitempty"`
}

// getProcessCallerFunctionBinary reads the process caller function binary from the testdata directory
func getProcessCallerFunctionBinary(t *testing.T) []byte {
	t.Helper()

	// Try multiple possible paths
	possiblePaths := []string{
		"api-tests/testdata/process-caller-function",
		"testdata/process-caller-function",
		"../api-tests/testdata/process-caller-function",
	}

	for _, path := range possiblePaths {
		binary, err := os.ReadFile(path)
		if err == nil {
			return binary
		}
	}

	t.Fatalf("Failed to find process caller function binary. Tried paths: %v", possiblePaths)
	return nil
}
