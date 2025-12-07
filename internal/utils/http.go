package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorResponse represents an error response returned when an API request fails.
type ErrorResponse struct {
	Error string `json:"error"` // Error message
}

// RespondError writes an error response with the given status code and message.
func RespondError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(ErrorResponse{Error: message}); err != nil {
		log.Printf("Failed to encode error response: %v", err)
	}
}

