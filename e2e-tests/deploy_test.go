// E2E tests for deploy endpoint
// These tests make real HTTP requests to a running server instance
// and verify the complete flow from HTTP request through database storage to HTTP response

package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"trezo-funk/internal/config"
	"trezo-funk/internal/database"
)

// getServerURL returns the server URL for e2e tests
func getServerURL() string {
	if url := os.Getenv("SERVER_URL"); url != "" {
		return url
	}
	return "http://localhost:8081"
}

// getAPIKey returns the API key for e2e tests
// The API key should be set in the environment by the test script
func getAPIKey(t *testing.T) string {
	t.Helper()
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		t.Fatal("API_KEY environment variable is required for e2e tests")
	}
	return apiKey
}

// addAuthHeader adds the Authorization header to an HTTP request
func addAuthHeader(req *http.Request, apiKey string) {
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))
}

// addJWTHeader adds the Authorization header with a JWT token to an HTTP request
func addJWTHeader(req *http.Request, token string) {
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
}

// execInContainer executes a command inside the test server container
// Returns stdout, stderr, and error
func execInContainer(t *testing.T, command ...string) (string, string, error) {
	t.Helper()
	containerName := "trezo-funk-test-server"
	args := append([]string{"exec", containerName}, command...)
	cmd := exec.Command("docker", args...)
	
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// getJWTToken gets a JWT token by calling the login endpoint
// It ensures the login function is deployed and caches the token for the test duration
func getJWTToken(t *testing.T) string {
	t.Helper()
	
	// Check cache first (token is valid for test duration)
	if cachedToken := os.Getenv("E2E_JWT_TOKEN"); cachedToken != "" {
		return cachedToken
	}
	
	serverURL := getServerURL()
	client := &http.Client{Timeout: 30 * time.Second}
	
	// Ensure login function is deployed
	ensureLoginFunctionDeployed(t, serverURL, client)
	
	// Call login endpoint
	loginURL := fmt.Sprintf("%s/api/auth/login", serverURL)
	loginBody := map[string]interface{}{
		"data": map[string]interface{}{
			"username": "testuser",
			"password": "testpass",
		},
	}
	loginJSON, err := json.Marshal(loginBody)
	if err != nil {
		t.Fatalf("Failed to marshal login request: %v", err)
	}
	
	loginReq, err := http.NewRequest("POST", loginURL, bytes.NewReader(loginJSON))
	if err != nil {
		t.Fatalf("Failed to create login request: %v", err)
	}
	loginReq.Header.Set("Content-Type", "application/json")
	
	loginResp, err := client.Do(loginReq)
	if err != nil {
		t.Fatalf("Failed to call login endpoint: %v", err)
	}
	defer loginResp.Body.Close()
	
	if loginResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(loginResp.Body)
		t.Fatalf("Login failed with status %d: %s", loginResp.StatusCode, string(body))
	}
	
	var loginResponse struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginResponse); err != nil {
		t.Fatalf("Failed to parse login response: %v", err)
	}
	
	if loginResponse.Token == "" {
		t.Fatal("Login returned empty token")
	}
	
	// Cache token in environment for this test run
	os.Setenv("E2E_JWT_TOKEN", loginResponse.Token)
	
	return loginResponse.Token
}

// ensureLoginFunctionDeployed ensures the login function is deployed
func ensureLoginFunctionDeployed(t *testing.T, serverURL string, client *http.Client) {
	t.Helper()
	
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)
	
	// Try to get login function binary
	loginBinary := getLoginFunctionBinary(t)
	
	// Deploy auth-login function
	envJSON := addMetaTypeToEnvJSON(t, "{}", "default")
	req := createMultipartFormRequest(t, deployURL, "auth-login", "Auth-login function for E2E tests", envJSON, loginBinary)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to deploy login function: %v", err)
	}
	resp.Body.Close()
	
	// Accept both 201 (new) and 200 (update) status codes
	// If it's 404 or other error, that's okay - function might already exist
	// We'll try to use it anyway
	_ = resp.StatusCode
}

// getTestConfig returns database configuration for e2e tests
func getTestConfig(t *testing.T) config.DatabaseConfig {
	t.Helper()

	cfg := config.DatabaseConfig{
		Host:        getEnvOrDefault("FUNK_DB_HOST", "localhost"),
		Port:        getEnvAsIntOrDefault("FUNK_DB_PORT", 5555),
		User:        getEnvOrDefault("FUNK_DB_USER", "test_user"),
		Password:    getEnvOrDefault("FUNK_DB_PASSWORD", "test_password"),
		Database:    getEnvOrDefault("FUNK_DB_NAME", "test_db"),
		MaxConns:    10,
		MinConns:    2,
		MaxIdleTime: 10 * time.Minute,
	}

	if cfg.User == "" {
		t.Fatal("FUNK_DB_USER is required for e2e tests")
	}
	if cfg.Password == "" {
		t.Fatal("FUNK_DB_PASSWORD is required for e2e tests")
	}
	if cfg.Database == "" {
		t.Fatal("FUNK_DB_NAME is required for e2e tests")
	}

	return cfg
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsIntOrDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	var value int
	_, err := fmt.Sscanf(valueStr, "%d", &value)
	if err != nil {
		return defaultValue
	}
	return value
}

// waitForServerReady waits for the server to be ready by checking the health endpoint
func waitForServerReady(t *testing.T, url string, maxWait time.Duration) {
	t.Helper()
	deadline := time.Now().Add(maxWait)
	healthURL := fmt.Sprintf("%s/health", url)

	for time.Now().Before(deadline) {
		resp, err := http.Get(healthURL)
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(500 * time.Millisecond)
	}

	t.Fatalf("Server at %s did not become ready within %v", url, maxWait)
}

// addMetaTypeToEnvJSON adds META_TYPE to the envJSON string
// If envJSON is empty or "{}", it creates a new JSON with META_TYPE
// If META_TYPE already exists, it updates it
// metaType should be "default", "process", "upload-handler", or "internal"
func addMetaTypeToEnvJSON(t *testing.T, envJSON string, metaType string) string {
	t.Helper()

	var envVars map[string]string
	if envJSON == "" || envJSON == "{}" {
		envVars = make(map[string]string)
	} else {
		if err := json.Unmarshal([]byte(envJSON), &envVars); err != nil {
			t.Fatalf("Failed to parse envJSON: %v", err)
		}
	}

	// Add or update META_TYPE
	envVars["META_TYPE"] = metaType

	// Remove PROCESS=true if it exists (replaced by META_TYPE=process)
	if metaType == "process" {
		delete(envVars, "PROCESS")
	}

	// Remove INTERNAL=true/1 if it exists (replaced by META_TYPE=internal)
	if metaType == "internal" {
		delete(envVars, "INTERNAL")
	}

	// Marshal back to JSON
	updatedJSON, err := json.Marshal(envVars)
	if err != nil {
		t.Fatalf("Failed to marshal envJSON: %v", err)
	}

	return string(updatedJSON)
}

// createMultipartFormRequest creates a multipart form request for deploy endpoint
func createMultipartFormRequest(t *testing.T, url, name, description, envJSON string, fileContent []byte) *http.Request {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	if name != "" {
		if err := writer.WriteField("name", name); err != nil {
			t.Fatalf("Failed to write name field: %v", err)
		}
	}
	if description != "" {
		if err := writer.WriteField("description", description); err != nil {
			t.Fatalf("Failed to write description field: %v", err)
		}
	}
	if envJSON != "" {
		if err := writer.WriteField("env", envJSON); err != nil {
			t.Fatalf("Failed to write env field: %v", err)
		}
	}
	if fileContent != nil {
		fileWriter, err := writer.CreateFormFile("file", "test.bin")
		if err != nil {
			t.Fatalf("Failed to create form file: %v", err)
		}
		if _, err := fileWriter.Write(fileContent); err != nil {
			t.Fatalf("Failed to write file content: %v", err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("Failed to close multipart writer: %v", err)
	}

	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	
	// Add authentication header
	addAuthHeader(req, getAPIKey(t))

	return req
}

// queryDatabaseForFunction queries the database to verify function was stored correctly
func queryDatabaseForFunction(t *testing.T, db *database.DB, functionID int) (name, description string, binary []byte) {
	t.Helper()
	ctx := context.Background()

	err := db.Pool.QueryRow(ctx,
		"SELECT name, description, \"binary\" FROM function WHERE id = $1",
		functionID,
	).Scan(&name, &description, &binary)
	if err != nil {
		t.Fatalf("Failed to query function from database: %v", err)
	}

	return name, description, binary
}

// queryDatabaseForEnvVars queries the database to verify environment variables were stored correctly
func queryDatabaseForEnvVars(t *testing.T, db *database.DB, functionID int) map[string]string {
	t.Helper()
	ctx := context.Background()

	rows, err := db.Pool.Query(ctx,
		"SELECT key, value FROM environment WHERE function_id = $1 ORDER BY key",
		functionID,
	)
	if err != nil {
		t.Fatalf("Failed to query environment variables: %v", err)
	}
	defer rows.Close()

	envVars := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			t.Fatalf("Failed to scan environment variable: %v", err)
		}
		envVars[key] = value
	}

	if err := rows.Err(); err != nil {
		t.Fatalf("Error iterating environment variables: %v", err)
	}

	return envVars
}

// DeployResponse represents the response structure from deploy endpoint
type DeployResponse struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsUpdate    bool      `json:"is_update"`
}

// getTestFunctionBinary reads the test function binary from the testdata directory
func getTestFunctionBinary(t *testing.T) []byte {
	t.Helper()

	// Try multiple possible paths
	possiblePaths := []string{
		"e2e-tests/testdata/test-function",
		"testdata/test-function",
		"../e2e-tests/testdata/test-function",
	}

	for _, path := range possiblePaths {
		binary, err := os.ReadFile(path)
		if err == nil {
			return binary
		}
	}

	t.Fatalf("Failed to find test function binary. Tried paths: %v", possiblePaths)
	return nil
}

// setupTestDB creates a database connection for e2e test verification
func setupTestDB(t *testing.T) *database.DB {
	t.Helper()
	ctx := context.Background()
	cfg := getTestConfig(t)

	db, err := database.New(ctx, cfg)
	if err != nil {
		t.Fatalf("Failed to connect to database: %v", err)
	}

	return db
}

// TestDeploy_NewFunction_E2E tests deploying a new function end-to-end
func TestDeploy_NewFunction_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for verification
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-function-%d", time.Now().UnixNano())
	description := "E2E test function description"
	binary := []byte("test binary data for e2e")
	envJSON := addMetaTypeToEnvJSON(t, `{"KEY1":"value1","KEY2":"value2"}`, "default")

	// Clean up after test
	ctx := context.Background()
	defer func() {
		// Delete function (which will cascade delete env vars)
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	// Create multipart form request
	req := createMultipartFormRequest(t, deployURL, name, description, envJSON, binary)

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Failed to make HTTP request: %v", err)
	}
	defer resp.Body.Close()

	// Verify response status
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected status code 201, got %d. Response: %s", resp.StatusCode, string(body))
	}

	// Verify Content-Type
	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", resp.Header.Get("Content-Type"))
	}

	// Parse response JSON
	var deployResp DeployResponse
	if err := json.NewDecoder(resp.Body).Decode(&deployResp); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	// Verify response metadata
	if deployResp.ID <= 0 {
		t.Errorf("Expected function ID > 0, got %d", deployResp.ID)
	}
	if deployResp.Name != name {
		t.Errorf("Expected name %s, got %s", name, deployResp.Name)
	}
	if deployResp.Description != description {
		t.Errorf("Expected description %s, got %s", description, deployResp.Description)
	}
	if deployResp.IsUpdate {
		t.Error("Expected IsUpdate to be false for new function")
	}
	if deployResp.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}
	if deployResp.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	// Verify function is stored in database
	dbName, dbDescription, dbBinary := queryDatabaseForFunction(t, db, deployResp.ID)
	if dbName != name {
		t.Errorf("Expected name %s in database, got %s", name, dbName)
	}
	if dbDescription != description {
		t.Errorf("Expected description %s in database, got %s", description, dbDescription)
	}
	if string(dbBinary) != string(binary) {
		t.Errorf("Expected binary %v in database, got %v", binary, dbBinary)
	}

	// Verify environment variables are stored correctly
	envVars := queryDatabaseForEnvVars(t, db, deployResp.ID)
	expectedEnvVars := map[string]string{
		"KEY1":      "value1",
		"KEY2":      "value2",
		"META_TYPE": "default",
	}
	if len(envVars) != len(expectedEnvVars) {
		t.Errorf("Expected %d environment variables, got %d", len(expectedEnvVars), len(envVars))
	}
	for key, expectedValue := range expectedEnvVars {
		if actualValue, ok := envVars[key]; !ok {
			t.Errorf("Expected environment variable %s not found", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected environment variable %s=%s, got %s", key, expectedValue, actualValue)
		}
	}
}

// TestDeploy_UpdateFunction_E2E tests updating an existing function end-to-end
func TestDeploy_UpdateFunction_E2E(t *testing.T) {
	serverURL := getServerURL()
	deployURL := fmt.Sprintf("%s/api/deploy", serverURL)

	// Wait for server to be ready
	waitForServerReady(t, serverURL, 30*time.Second)

	// Setup database connection for verification
	db := setupTestDB(t)
	defer db.Close()

	// Test data
	name := fmt.Sprintf("test-e2e-update-%d", time.Now().UnixNano())
	description1 := "First description"
	description2 := "Updated description"
	binary1 := []byte("first binary data")
	binary2 := []byte("updated binary data")
	envJSON1 := addMetaTypeToEnvJSON(t, `{"KEY1":"value1"}`, "default")
	envJSON2 := addMetaTypeToEnvJSON(t, `{"KEY2":"value2","KEY3":"value3"}`, "default")

	// Clean up after test
	ctx := context.Background()
	defer func() {
		_, _ = db.Pool.Exec(ctx, "DELETE FROM function WHERE name = $1", name)
	}()

	client := &http.Client{Timeout: 30 * time.Second}

	// First deployment - should return 201 Created
	req1 := createMultipartFormRequest(t, deployURL, name, description1, envJSON1, binary1)
	resp1, err := client.Do(req1)
	if err != nil {
		t.Fatalf("Failed to make first HTTP request: %v", err)
	}
	defer resp1.Body.Close()

	if resp1.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp1.Body)
		t.Fatalf("Expected status code 201 for first deployment, got %d. Response: %s", resp1.StatusCode, string(body))
	}

	var deployResp1 DeployResponse
	if err := json.NewDecoder(resp1.Body).Decode(&deployResp1); err != nil {
		t.Fatalf("Failed to parse first response JSON: %v", err)
	}

	if deployResp1.IsUpdate {
		t.Error("Expected IsUpdate to be false for first deployment")
	}

	firstUpdatedAt := deployResp1.UpdatedAt

	// Wait a bit to ensure timestamps differ
	time.Sleep(1 * time.Second)

	// Second deployment - should return 200 OK
	req2 := createMultipartFormRequest(t, deployURL, name, description2, envJSON2, binary2)
	resp2, err := client.Do(req2)
	if err != nil {
		t.Fatalf("Failed to make second HTTP request: %v", err)
	}
	defer resp2.Body.Close()

	if resp2.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp2.Body)
		t.Fatalf("Expected status code 200 for second deployment, got %d. Response: %s", resp2.StatusCode, string(body))
	}

	var deployResp2 DeployResponse
	if err := json.NewDecoder(resp2.Body).Decode(&deployResp2); err != nil {
		t.Fatalf("Failed to parse second response JSON: %v", err)
	}

	// Verify update response
	if deployResp2.ID != deployResp1.ID {
		t.Errorf("Expected same function ID, got %d != %d", deployResp2.ID, deployResp1.ID)
	}
	if !deployResp2.IsUpdate {
		t.Error("Expected IsUpdate to be true for second deployment")
	}
	if !deployResp2.UpdatedAt.After(firstUpdatedAt) {
		t.Errorf("Expected UpdatedAt to change, got %v <= %v", deployResp2.UpdatedAt, firstUpdatedAt)
	}

	// Verify function binary is replaced in database
	_, _, dbBinary := queryDatabaseForFunction(t, db, deployResp2.ID)
	if string(dbBinary) != string(binary2) {
		t.Errorf("Expected updated binary %v in database, got %v", binary2, dbBinary)
	}

	// Verify environment variables are replaced (old vars removed, new vars added)
	envVars := queryDatabaseForEnvVars(t, db, deployResp2.ID)
	expectedEnvVars := map[string]string{
		"KEY2":     "value2",
		"KEY3":     "value3",
		"META_TYPE": "default",
	}
	if len(envVars) != len(expectedEnvVars) {
		t.Errorf("Expected %d environment variables after update, got %d: %v", len(expectedEnvVars), len(envVars), envVars)
	}
	for key, expectedValue := range expectedEnvVars {
		if actualValue, ok := envVars[key]; !ok {
			t.Errorf("Expected environment variable %s not found after update", key)
		} else if actualValue != expectedValue {
			t.Errorf("Expected environment variable %s=%s, got %s", key, expectedValue, actualValue)
		}
	}

	// Verify old environment variable is removed
	if _, ok := envVars["KEY1"]; ok {
		t.Error("Expected old environment variable KEY1 to be removed")
	}
}

