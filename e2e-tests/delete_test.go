// E2E tests for function deletion endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete deletion flow including database and filesystem cleanup

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"
)

// TestDelete_Success_E2E tests successful function deletion with complete cleanup
func TestDelete_Success_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for verification
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-delete-%d", time.Now().UnixNano())
	description := "E2E test function for deletion"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_DELETE_KEY1":"value1","TEST_DELETE_KEY2":"value2"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Deploy function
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

	var deployResp DeployResponse
	if err := json.NewDecoder(resp.Body).Decode(&deployResp); err != nil {
		t.Fatalf("Failed to parse deploy response: %v", err)
	}

	functionID := deployResp.ID

	// Create cached files by executing the function
	funkURL := fmt.Sprintf("%s/api/funk/%s", serverURL, name)
	requestBody := map[string]interface{}{
		"data": map[string]interface{}{
			"message": "test",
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
	funkResp.Body.Close()

	if funkResp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status code 200 for funk execution, got %d", funkResp.StatusCode)
	}

	// Verify cached files exist in container
	cacheDir := "/tmp/trezo-funk"
	pattern := fmt.Sprintf("%s/%d-*", cacheDir, functionID)
	stdout, stderr, err := execInContainer(t, "sh", "-c", fmt.Sprintf("ls -1 %s 2>/dev/null || true", pattern))
	if err != nil {
		t.Fatalf("Failed to list cache files: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	
	// Count non-empty lines
	fileCount := 0
	for _, line := range bytes.Split([]byte(stdout), []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			fileCount++
		}
	}
	
	if fileCount == 0 {
		t.Fatalf("Expected cached files to exist, found none matching pattern: %s", pattern)
	}

	// Verify function exists in database
	ctx := context.Background()
	var dbName string
	err = db.Pool.QueryRow(ctx, "SELECT name FROM function WHERE id = $1", functionID).Scan(&dbName)
	if err != nil {
		t.Fatalf("Function should exist in database before deletion: %v", err)
	}

	// Verify environment variables exist in database
	envVars := queryDatabaseForEnvVars(t, db, functionID)
	// Should have TEST_DELETE_KEY1, TEST_DELETE_KEY2, and META_TYPE
	if len(envVars) != 3 {
		t.Errorf("Expected 3 environment variables before deletion (including META_TYPE), got %d: %v", len(envVars), envVars)
	}

	// Delete function
	deleteURL := fmt.Sprintf("%s/api/resource/%s/delete", serverURL, name)
	deleteReq, err := http.NewRequest("DELETE", deleteURL, nil)
	if err != nil {
		t.Fatalf("Failed to create delete request: %v", err)
	}
	addAuthHeader(deleteReq, getAPIKey(t))

	deleteResp, err := client.Do(deleteReq)
	if err != nil {
		t.Fatalf("Failed to delete function: %v", err)
	}
	defer deleteResp.Body.Close()

	// Verify response status
	if deleteResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(deleteResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", deleteResp.StatusCode, string(body))
	}

	// Verify response body is empty
	body, err := io.ReadAll(deleteResp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}
	if len(body) != 0 {
		t.Errorf("Expected empty response body, got: %s", string(body))
	}

	// Verify function is deleted from database
	err = db.Pool.QueryRow(ctx, "SELECT name FROM function WHERE id = $1", functionID).Scan(&dbName)
	if err == nil {
		t.Error("Function should be deleted from database")
	}

	// Verify environment variables are deleted (CASCADE)
	envVarsAfter := queryDatabaseForEnvVars(t, db, functionID)
	if len(envVarsAfter) != 0 {
		t.Errorf("Expected 0 environment variables after deletion, got %d", len(envVarsAfter))
	}

	// Verify cached files are deleted in container
	stdout, stderr, err = execInContainer(t, "sh", "-c", fmt.Sprintf("ls -1 %s 2>/dev/null || true", pattern))
	if err != nil {
		t.Fatalf("Failed to list cache files after deletion: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	
	// Count non-empty lines
	fileCountAfter := 0
	for _, line := range bytes.Split([]byte(stdout), []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			fileCountAfter++
		}
	}
	
	if fileCountAfter != 0 {
		t.Errorf("Expected all cached files to be deleted, found %d files: %s", fileCountAfter, stdout)
	}
}

// TestDelete_Idempotent_E2E tests idempotent deletion (deleting non-existent function)
func TestDelete_Idempotent_E2E(t *testing.T) {
	serverURL := getServerURL()

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Delete non-existent function
	name := fmt.Sprintf("non-existent-function-%d", time.Now().UnixNano())
	deleteURL := fmt.Sprintf("%s/api/resource/%s/delete", serverURL, name)

	client := &http.Client{Timeout: 30 * time.Second}
	deleteReq, err := http.NewRequest("DELETE", deleteURL, nil)
	if err != nil {
		t.Fatalf("Failed to create delete request: %v", err)
	}
	addAuthHeader(deleteReq, getAPIKey(t))

	deleteResp, err := client.Do(deleteReq)
	if err != nil {
		t.Fatalf("Failed to delete function: %v", err)
	}
	defer deleteResp.Body.Close()

	// Verify response status is 200 OK (idempotent)
	if deleteResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(deleteResp.Body)
		t.Fatalf("Expected status code 200 for idempotent deletion, got %d. Response: %s", deleteResp.StatusCode, string(body))
	}

	// Verify response body is empty
	body, err := io.ReadAll(deleteResp.Body)
	if err != nil {
		t.Fatalf("Failed to read response body: %v", err)
	}
	if len(body) != 0 {
		t.Errorf("Expected empty response body, got: %s", string(body))
	}
}

// TestDelete_MultipleCachedFiles_E2E tests deletion with multiple cached files
func TestDelete_MultipleCachedFiles_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for cleanup
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-delete-multi-%d", time.Now().UnixNano())
	description := "E2E test function for deletion with multiple cached files"
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_MULTI":"value"}`, "default")

	// Read test function binary
	binary := getTestFunctionBinary(t)

	// Deploy function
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

	var deployResp DeployResponse
	if err := json.NewDecoder(resp.Body).Decode(&deployResp); err != nil {
		t.Fatalf("Failed to parse deploy response: %v", err)
	}

	functionID := deployResp.ID

	// Create multiple cached files manually inside the container
	cacheDir := "/tmp/trezo-funk"
	
	// Ensure cache directory exists in container
	_, _, err = execInContainer(t, "mkdir", "-p", cacheDir)
	if err != nil {
		t.Fatalf("Failed to create cache directory in container: %v", err)
	}

	// Create multiple binary files with different timestamps
	timestamps := []int64{1234567890, 1234567891, 1234567892}
	for _, ts := range timestamps {
		binaryPath := fmt.Sprintf("%s/%d-%d", cacheDir, functionID, ts)
		jsonPath := fmt.Sprintf("%s/%d-%d.json", cacheDir, functionID, ts)

		// Create binary file using echo and redirect (Alpine doesn't have printf by default)
		stdout, stderr, err := execInContainer(t, "sh", "-c", fmt.Sprintf("echo -n 'test binary' > %s", binaryPath))
		if err != nil {
			t.Fatalf("Failed to create test binary file %s: %v (stdout: %s, stderr: %s)", binaryPath, err, stdout, stderr)
		}
		
		// Set executable permission
		_, _, err = execInContainer(t, "chmod", "755", binaryPath)
		if err != nil {
			t.Fatalf("Failed to set permissions on binary file %s: %v", binaryPath, err)
		}
		
		// Create JSON file
		stdout, stderr, err = execInContainer(t, "sh", "-c", fmt.Sprintf("echo -n '{}' > %s", jsonPath))
		if err != nil {
			t.Fatalf("Failed to create test JSON file %s: %v (stdout: %s, stderr: %s)", jsonPath, err, stdout, stderr)
		}
	}

	// Create files for a different function ID to verify they're not affected
	otherFunctionID := functionID + 1000
	otherBinaryPath := fmt.Sprintf("%s/%d-1234567890", cacheDir, otherFunctionID)
	otherJSONPath := fmt.Sprintf("%s/%d-1234567890.json", cacheDir, otherFunctionID)
	
	stdout, stderr, err := execInContainer(t, "sh", "-c", fmt.Sprintf("echo -n 'other binary' > %s", otherBinaryPath))
	if err != nil {
		t.Fatalf("Failed to create other binary file: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	_, _, err = execInContainer(t, "chmod", "755", otherBinaryPath)
	if err != nil {
		t.Fatalf("Failed to set permissions on other binary file: %v", err)
	}
	
	stdout, stderr, err = execInContainer(t, "sh", "-c", fmt.Sprintf("echo -n '{}' > %s", otherJSONPath))
	if err != nil {
		t.Fatalf("Failed to create other JSON file: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}

	// Verify all files exist before deletion using ls in container
	pattern := fmt.Sprintf("%s/%d-*", cacheDir, functionID)
	stdout, stderr, err = execInContainer(t, "sh", "-c", fmt.Sprintf("ls -1 %s", pattern))
	if err != nil {
		t.Fatalf("Failed to list cache files: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	
	// Count non-empty lines (each file is one line)
	fileCount := 0
	for _, line := range bytes.Split([]byte(stdout), []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			fileCount++
		}
	}
	
	if fileCount != 6 { // 3 binaries + 3 JSON files
		t.Errorf("Expected 6 cached files before deletion, found %d. Files: %s", fileCount, stdout)
	}

	// Delete function
	deleteURL := fmt.Sprintf("%s/api/resource/%s/delete", serverURL, name)
	deleteReq, err := http.NewRequest("DELETE", deleteURL, nil)
	if err != nil {
		t.Fatalf("Failed to create delete request: %v", err)
	}
	addAuthHeader(deleteReq, getAPIKey(t))

	deleteResp, err := client.Do(deleteReq)
	if err != nil {
		t.Fatalf("Failed to delete function: %v", err)
	}
	defer deleteResp.Body.Close()

	// Verify response status
	if deleteResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(deleteResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", deleteResp.StatusCode, string(body))
	}

	// Verify all matching files are deleted using ls in container
	stdout, stderr, err = execInContainer(t, "sh", "-c", fmt.Sprintf("ls -1 %s 2>/dev/null || true", pattern))
	if err != nil {
		t.Fatalf("Failed to list cache files after deletion: %v (stdout: %s, stderr: %s)", err, stdout, stderr)
	}
	
	// Count non-empty lines
	fileCountAfter := 0
	for _, line := range bytes.Split([]byte(stdout), []byte("\n")) {
		if len(bytes.TrimSpace(line)) > 0 {
			fileCountAfter++
		}
	}
	
	if fileCountAfter != 0 {
		t.Errorf("Expected all cached files to be deleted, found %d files: %s", fileCountAfter, stdout)
	}

	// Verify files for other function ID are not affected
	stdout, stderr, err = execInContainer(t, "test", "-f", otherBinaryPath)
	if err != nil {
		t.Error("Other function's binary file should not be deleted")
	}
	stdout, stderr, err = execInContainer(t, "test", "-f", otherJSONPath)
	if err != nil {
		t.Error("Other function's JSON file should not be deleted")
	}

	// Clean up other function's files
	execInContainer(t, "rm", "-f", otherBinaryPath, otherJSONPath)
}

// TestDelete_RunningProcess_E2E tests deletion of a long-running process
// This verifies that deletion stops running processes before removing them
func TestDelete_RunningProcess_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for verification
	db := setupTestDB(t)
	defer db.Close()

	// Test data - deploy as a long-running process
	name := fmt.Sprintf("test-e2e-delete-process-%d", time.Now().UnixNano())
	description := "E2E test process for deletion"
	// Include META_TYPE=process to mark as long-running process
	envJSON := addMetaTypeToEnvJSON(t, `{"TEST_DELETE_PROCESS":"value1"}`, "process")

	// Read test function binary
	binary := getTestFunctionBinary(t)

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

	var deployResp DeployResponse
	if err := json.NewDecoder(resp.Body).Decode(&deployResp); err != nil {
		t.Fatalf("Failed to parse deploy response: %v", err)
	}

	functionID := deployResp.ID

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

	// Verify function exists in database
	ctx := context.Background()
	var dbName string
	err = db.Pool.QueryRow(ctx, "SELECT name FROM function WHERE id = $1", functionID).Scan(&dbName)
	if err != nil {
		t.Fatalf("Function should exist in database before deletion: %v", err)
	}

	// Verify it's marked as a process by checking status endpoint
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
	found := false
	for _, f := range functions {
		funcMap := f.(map[string]interface{})
		if funcMap["name"] == name {
			found = true
			isProcess, ok := funcMap["is_process"].(bool)
			if !ok || !isProcess {
				t.Errorf("Expected function to be marked as process, got is_process=%v", funcMap["is_process"])
			}
			break
		}
	}
	if !found {
		t.Errorf("Function %s not found in status response", name)
	}

	// Delete function (should stop process if running)
	deleteURL := fmt.Sprintf("%s/api/resource/%s/delete", serverURL, name)
	deleteReq, err := http.NewRequest("DELETE", deleteURL, nil)
	if err != nil {
		t.Fatalf("Failed to create delete request: %v", err)
	}
	addAuthHeader(deleteReq, getAPIKey(t))

	deleteResp, err := client.Do(deleteReq)
	if err != nil {
		t.Fatalf("Failed to delete function: %v", err)
	}
	defer deleteResp.Body.Close()

	// Verify response status
	if deleteResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(deleteResp.Body)
		t.Fatalf("Expected status code 200, got %d. Response: %s", deleteResp.StatusCode, string(body))
	}

	// Verify function is deleted from database
	err = db.Pool.QueryRow(ctx, "SELECT name FROM function WHERE id = $1", functionID).Scan(&dbName)
	if err == nil {
		t.Error("Function should be deleted from database")
	}

	// Verify function is removed from status
	statusResp2, err := client.Do(statusReq)
	if err != nil {
		t.Fatalf("Failed to get status after deletion: %v", err)
	}
	defer statusResp2.Body.Close()

	if statusResp2.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(statusResp2.Body)
		t.Fatalf("Expected status code 200 for status after deletion, got %d. Response: %s", statusResp2.StatusCode, string(body))
	}

	var statusData2 map[string]interface{}
	if err := json.NewDecoder(statusResp2.Body).Decode(&statusData2); err != nil {
		t.Fatalf("Failed to parse status response after deletion: %v", err)
	}

	functions2, ok := statusData2["functions"].([]interface{})
	if !ok {
		t.Fatalf("Expected functions array in status response after deletion")
	}

	// Verify function is no longer in status
	for _, f := range functions2 {
		funcMap := f.(map[string]interface{})
		if funcMap["name"] == name {
			t.Errorf("Function %s should not appear in status after deletion", name)
			break
		}
	}
}

