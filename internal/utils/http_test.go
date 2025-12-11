package utils

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnitRespondError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		message    string
	}{
		{
			name:       "Bad Request",
			statusCode: http.StatusBadRequest,
			message:    "invalid input",
		},
		{
			name:       "Not Found",
			statusCode: http.StatusNotFound,
			message:    "resource not found",
		},
		{
			name:       "Internal Server Error",
			statusCode: http.StatusInternalServerError,
			message:    "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			RespondError(w, tt.statusCode, tt.message)

			// Verify status code
			if w.Code != tt.statusCode {
				t.Errorf("Expected status code %d, got %d", tt.statusCode, w.Code)
			}

			// Verify Content-Type header
			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
			}

			// Verify response body
			var errorResp ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
				t.Fatalf("Failed to parse error response JSON: %v", err)
			}

			if errorResp.Error != tt.message {
				t.Errorf("Expected error message '%s', got '%s'", tt.message, errorResp.Error)
			}
		})
	}
}

func TestUnitErrorResponse_JSONStructure(t *testing.T) {
	// Verify ErrorResponse has the correct JSON structure
	resp := ErrorResponse{Error: "test error"}
	jsonData, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Failed to marshal ErrorResponse: %v", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(jsonData, &result); err != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", err)
	}

	if result["error"] != "test error" {
		t.Errorf("Expected error field to be 'test error', got '%v'", result["error"])
	}
}

