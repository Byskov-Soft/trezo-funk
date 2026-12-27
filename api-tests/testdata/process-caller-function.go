// Process that waits for a timeout and then makes function calls using INTERNAL_KEY
// - Waits for PROCESS_CALL_TIMEOUT seconds (default: 2)
// - Makes a function call to TARGET_FUNCTION using INTERNAL_KEY
// - Writes call result to a file in /tmp/trezo-funk
// - Continues running (long-running process)
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// CallResponse represents the response written to the output file
type CallResponse struct {
	Status         string                 `json:"status"`
	Message        string                 `json:"message,omitempty"`
	CallResult     map[string]interface{} `json:"call_result,omitempty"`
	CallError      string                 `json:"call_error,omitempty"`
	InternalKey    string                 `json:"internal_key,omitempty"`
	TargetFunction string                 `json:"target_function,omitempty"`
	Timestamp      string                 `json:"timestamp,omitempty"`
}

func main() {
	// Get timeout from environment variable (seconds)
	timeoutStr := os.Getenv("PROCESS_CALL_TIMEOUT")
	if timeoutStr == "" {
		timeoutStr = "2"
	}
	timeout, err := strconv.Atoi(timeoutStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid PROCESS_CALL_TIMEOUT: %v\n", err)
		os.Exit(1)
	}

	// Get target function name from environment
	targetFunction := os.Getenv("TARGET_FUNCTION")
	if targetFunction == "" {
		fmt.Fprintf(os.Stderr, "TARGET_FUNCTION environment variable is required\n")
		os.Exit(1)
	}

	// Get call data from environment (JSON string, optional)
	callDataJSON := os.Getenv("CALL_DATA")
	callData := make(map[string]interface{})
	if callDataJSON != "" {
		if err := json.Unmarshal([]byte(callDataJSON), &callData); err != nil {
			fmt.Fprintf(os.Stderr, "Invalid CALL_DATA JSON: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Default call data
		callData = map[string]interface{}{
			"message": "hello from process",
			"value":   123,
		}
	}

	// Get output file path from environment
	outputPath := os.Getenv("PROCESS_OUTPUT_PATH")
	if outputPath == "" {
		// Default to /tmp/trezo-funk (mounted in Docker)
		outputPath = fmt.Sprintf("/tmp/trezo-funk/process-caller-%s-%d.json", targetFunction, time.Now().UnixNano())
	}

	// Get SRV_INTERNAL_KEY from environment
	internalKey := os.Getenv("SRV_INTERNAL_KEY")
	if internalKey == "" {
		fmt.Fprintf(os.Stderr, "SRV_INTERNAL_KEY environment variable is required\n")
		os.Exit(1)
	}

	// Get SERVER_URL from environment or use default
	// Note: When running in Docker container, use localhost:8080 (internal port)
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		// Default to container internal port (processes run in same container as server)
		serverURL = "http://localhost:8080"
	}

	fmt.Fprintf(os.Stderr, "Process caller starting, will call %s after %d seconds\n", targetFunction, timeout)
	fmt.Fprintf(os.Stderr, "Output will be written to: %s\n", outputPath)

	// Wait for timeout
	time.Sleep(time.Duration(timeout) * time.Second)

	fmt.Fprintf(os.Stderr, "Timeout expired, making function call to %s\n", targetFunction)

	// Make the function call
	callResp := makeFunctionCall(targetFunction, callData, internalKey, serverURL)
	callResp.Timestamp = time.Now().Format(time.RFC3339)

	// Write result to file
	if err := writeOutput(outputPath, callResp); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to write output: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Function call completed, result written to %s\n", outputPath)
	fmt.Fprintf(os.Stderr, "Process continuing to run...\n")

	// Keep process running (long-running process)
	// In a real scenario, this would wait for events, schedule, etc.
	select {} // Block forever
}

func makeFunctionCall(targetFunction string, callData map[string]interface{}, internalKey, serverURL string) CallResponse {
	// Prepare request payload for target function
	requestPayload := map[string]interface{}{
		"data": callData,
	}
	requestJSON, err := json.Marshal(requestPayload)
	if err != nil {
		return CallResponse{
			Status:         "error",
			CallError:      fmt.Sprintf("Failed to marshal request: %v", err),
			InternalKey:    internalKey,
			TargetFunction: targetFunction,
		}
	}

	// Make HTTP request to target function
	callURL := fmt.Sprintf("%s/api/funk/%s", serverURL, targetFunction)
	req, err := http.NewRequest("POST", callURL, bytes.NewReader(requestJSON))
	if err != nil {
		return CallResponse{
			Status:         "error",
			CallError:      fmt.Sprintf("Failed to create request: %v", err),
			InternalKey:    internalKey,
			TargetFunction: targetFunction,
		}
	}

	req.Header.Set("Content-Type", "application/json")
	// Use INTERNAL_KEY for function-to-function calls
	req.Header.Set("INTERNAL_KEY", internalKey)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return CallResponse{
			Status:         "error",
			CallError:      fmt.Sprintf("HTTP request failed: %v", err),
			InternalKey:    internalKey,
			TargetFunction: targetFunction,
		}
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return CallResponse{
			Status:         "error",
			CallError:      fmt.Sprintf("Failed to read response: %v", err),
			InternalKey:    internalKey,
			TargetFunction: targetFunction,
		}
	}

	// Parse response JSON
	var callResult map[string]interface{}
	if err := json.Unmarshal(respBody, &callResult); err != nil {
		return CallResponse{
			Status:         "error",
			CallError:      fmt.Sprintf("Failed to parse response JSON: %v", err),
			InternalKey:    internalKey,
			TargetFunction: targetFunction,
		}
	}

	// Create response
	callResp := CallResponse{
		Status:         "success",
		CallResult:     callResult,
		InternalKey:    internalKey,
		TargetFunction: targetFunction,
	}

	if resp.StatusCode != http.StatusOK {
		callResp.Status = "error"
		callResp.CallError = fmt.Sprintf("HTTP status %d: %v", resp.StatusCode, callResult)
	}

	return callResp
}

func writeOutput(outputPath string, callResp CallResponse) error {
	// Ensure directory exists
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	// Marshal to JSON
	outputJSON, err := json.Marshal(callResp)
	if err != nil {
		return fmt.Errorf("failed to marshal output: %v", err)
	}

	// Write to file
	if err := os.WriteFile(outputPath, outputJSON, 0644); err != nil {
		return fmt.Errorf("failed to write output file: %v", err)
	}

	return nil
}
