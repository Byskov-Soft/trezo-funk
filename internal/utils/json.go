package utils

import "encoding/json"

// IsValidJSON checks if a string is valid JSON.
func IsValidJSON(str string) bool {
	var js json.RawMessage
	return json.Unmarshal([]byte(str), &js) == nil
}

