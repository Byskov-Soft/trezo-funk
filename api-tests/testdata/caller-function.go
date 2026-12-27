// Test function that calls another function using INTERNAL_KEY
// This function reads environment variables and a JSON input file,
// then makes an HTTP call to another function and outputs the result.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Output represents the JSON structure output by the caller function
type Output struct {
	Status         string                 `json:"status"`
	Message        string                 `json:"message,omitempty"`
	CallResult     map[string]interface{} `json:"call_result,omitempty"`
	CallError      string                 `json:"call_error,omitempty"`
	InternalKey    string                 `json:"internal_key,omitempty"`
	TargetFunction string                 `json:"target_function,omitempty"`
}

func main() {
	// Check if JSON file path argument is provided
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <json-file-path>\n", os.Args[0])
		os.Exit(1)
	}

	jsonFilePath := os.Args[1]

	// Read JSON input file
	jsonData, err := os.ReadFile(jsonFilePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to read JSON file: %v\n", err)
		os.Exit(1)
	}

	// Parse JSON input
	var input map[string]interface{}
	if err := json.Unmarshal(jsonData, &input); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse JSON: %v\n", err)
		os.Exit(1)
	}

	// Extract target function name from input
	targetFunction, ok := input["target_function"].(string)
	if !ok {
		output := Output{
			Status:  "error",
			Message: "target_function is required in input data",
		}
		writeOutput(output)
		os.Exit(1)
	}

	// Get SRV_INTERNAL_KEY from environment (required)
	internalKey := os.Getenv("SRV_INTERNAL_KEY")
	if internalKey == "" {
		output := Output{
			Status:  "error",
			Message: "SRV_INTERNAL_KEY not found in environment",
		}
		writeOutput(output)
		os.Exit(1)
	}

	// Get SERVER_URL from environment or use default
	// Note: When running in Docker container, use localhost:8080 (internal port)
	// When running on host, use localhost:8081 (mapped port)
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		// Default to container internal port (functions run in same container as server)
		serverURL = "http://localhost:8080"
	}

	// Prepare request payload
	requestPayload := map[string]interface{}{
		"data": input["call_data"],
	}
	requestJSON, err := json.Marshal(requestPayload)
	if err != nil {
		output := Output{
			Status:  "error",
			Message: fmt.Sprintf("Failed to marshal request: %v", err),
		}
		writeOutput(output)
		os.Exit(1)
	}

	// Make HTTP request to target function
	callURL := fmt.Sprintf("%s/api/funk/%s", serverURL, targetFunction)
	req, err := http.NewRequest("POST", callURL, bytes.NewReader(requestJSON))
	if err != nil {
		output := Output{
			Status:  "error",
			Message: fmt.Sprintf("Failed to create request: %v", err),
		}
		writeOutput(output)
		os.Exit(1)
	}

	req.Header.Set("Content-Type", "application/json")
	// Use INTERNAL_KEY for function-to-function calls
	req.Header.Set("INTERNAL_KEY", internalKey)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		output := Output{
			Status:    "error",
			CallError: fmt.Sprintf("HTTP request failed: %v", err),
		}
		writeOutput(output)
		os.Exit(1)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		output := Output{
			Status:    "error",
			CallError: fmt.Sprintf("Failed to read response: %v", err),
		}
		writeOutput(output)
		os.Exit(1)
	}

	// Parse response JSON
	var callResult map[string]interface{}
	if err := json.Unmarshal(body, &callResult); err != nil {
		output := Output{
			Status:    "error",
			CallError: fmt.Sprintf("Failed to parse response JSON: %v", err),
		}
		writeOutput(output)
		os.Exit(1)
	}

	// Create output
	output := Output{
		Status:         "success",
		CallResult:     callResult,
		InternalKey:    internalKey,
		TargetFunction: targetFunction,
	}

	if resp.StatusCode != http.StatusOK {
		output.Status = "error"
		output.CallError = fmt.Sprintf("HTTP status %d: %v", resp.StatusCode, callResult)
	}

	writeOutput(output)
}

func writeOutput(output Output) {
	outputJSON, err := json.Marshal(output)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal output: %v\n", err)
		os.Exit(1)
	}

	jsonOutPath := os.Getenv("SRV_JSON_OUT")
	if jsonOutPath == "" {
		fmt.Fprintf(os.Stderr, "SRV_JSON_OUT environment variable is not set\n")
		os.Exit(1)
	}

	if err := os.WriteFile(jsonOutPath, outputJSON, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output file: %v\n", err)
		os.Exit(1)
	}
}
