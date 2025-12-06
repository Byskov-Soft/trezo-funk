package utils

import (
	"bytes"
	"encoding/json"
)

// IsValidJSON checks if a string is valid JSON and is either an object or array.
// It returns false for primitive JSON values (strings, numbers, booleans, null).
// It also returns false for objects with duplicate keys.
func IsValidJSON(str string) bool {
	if str == "" {
		return false
	}
	
	// Trim whitespace to check first character
	trimmed := []byte(str)
	start := 0
	for start < len(trimmed) && (trimmed[start] == ' ' || trimmed[start] == '\t' || trimmed[start] == '\n' || trimmed[start] == '\r') {
		start++
	}
	if start >= len(trimmed) {
		return false
	}
	
	// Must start with '{' (object) or '[' (array)
	firstChar := trimmed[start]
	if firstChar != '{' && firstChar != '[' {
		return false
	}
	
	// Check for duplicate keys in objects
	if firstChar == '{' {
		if hasDuplicateKeys(str) {
			return false
		}
	}
	
	// Validate it's valid JSON
	var js json.RawMessage
	if err := json.Unmarshal([]byte(str), &js); err != nil {
		return false
	}
	
	return true
}

// hasDuplicateKeys checks if a JSON object string has duplicate keys by using a decoder.
func hasDuplicateKeys(jsonStr string) bool {
	dec := json.NewDecoder(bytes.NewReader([]byte(jsonStr)))
	
	// Read the opening brace
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return false
	}
	
	keys := make(map[string]bool)
	
	for dec.More() {
		// Read the key
		key, err := dec.Token()
		if err != nil {
			return false
		}
		
		keyStr, ok := key.(string)
		if !ok {
			return false
		}
		
		// Check for duplicate
		if keys[keyStr] {
			return true
		}
		keys[keyStr] = true
		
		// Skip the value by reading the next token
		if err := skipValue(dec); err != nil {
			return false
		}
	}
	
	return false
}

// skipValue skips a JSON value (object, array, or primitive).
func skipValue(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	
	switch v := tok.(type) {
	case json.Delim:
		if v == '{' {
			// Skip object
			for dec.More() {
				// Skip key
				if _, err := dec.Token(); err != nil {
					return err
				}
				// Skip value
				if err := skipValue(dec); err != nil {
					return err
				}
			}
			// Read closing brace
			if _, err := dec.Token(); err != nil {
				return err
			}
		} else if v == '[' {
			// Skip array
			for dec.More() {
				if err := skipValue(dec); err != nil {
					return err
				}
			}
			// Read closing bracket
			if _, err := dec.Token(); err != nil {
				return err
			}
		}
	}
	
	return nil
}

