// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for multipart form handling)
// - Database: Mocked (using mockFunctionUpserter interface)
// - File operations: Real (multipart form file handling)

package deployer

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"trezo-funk/internal/database"
)

// mockFunctionUpserter is a mock implementation of FunctionUpserter for testing.
type mockFunctionUpserter struct {
	upsertFunc func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error)
}

func (m *mockFunctionUpserter) UpsertFunction(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
	if m.upsertFunc != nil {
		return m.upsertFunc(ctx, name, description, binary, envVars)
	}
	return nil, errors.New("mock not configured")
}

func TestDeploy_Success(t *testing.T) {
	// Create mock that returns success
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			if name != "test-function" {
				t.Errorf("Expected name 'test-function', got '%s'", name)
			}
			if description != "test description" {
				t.Errorf("Expected description 'test description', got '%s'", description)
			}
			if len(binary) == 0 {
				t.Error("Expected non-empty binary data")
			}
			if len(envVars) != 1 || envVars["KEY"] != "value" {
				t.Errorf("Expected env vars map with KEY=value, got %v", envVars)
			}
			return &database.FunctionResult{
				ID:          1,
				Name:        name,
				Description: description,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				IsUpdate:    false,
			}, nil
		},
	}

	service := New(mockDB)

	// Create multipart form request
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", "test-function")
	writer.WriteField("description", "test description")
	writer.WriteField("env", `{"KEY":"value"}`)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	fileWriter.Write([]byte("binary data"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	result, err := service.Deploy(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.ID != 1 {
		t.Errorf("Expected ID 1, got %d", result.ID)
	}
	if result.IsUpdate {
		t.Error("Expected IsUpdate to be false for new function")
	}
}

func TestDeploy_DatabaseError(t *testing.T) {
	// Create mock that returns database error
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			return nil, errors.New("database connection failed")
		},
	}

	service := New(mockDB)

	// Create multipart form request
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", "test-function")
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	fileWriter.Write([]byte("binary data"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	result, err := service.Deploy(context.Background(), req)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on error")
	}
	if err.Type != ErrorTypeDatabase {
		t.Errorf("Expected ErrorTypeDatabase, got %v", err.Type)
	}
}

func TestDeploy_ValidationError(t *testing.T) {
	mockDB := &mockFunctionUpserter{}
	service := New(mockDB)

	// Create request with invalid name (too long - validation error, not parse error)
	// Name must be max 255 chars, so create a name with 256 chars
	longName := strings.Repeat("a", 256)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", longName) // Name too long will fail validation (max=255)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	fileWriter.Write([]byte("binary data"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	result, err := service.Deploy(context.Background(), req)
	if err == nil {
		t.Fatal("Expected validation error, got nil")
	}
	if result != nil {
		t.Error("Expected nil result on validation error")
	}
	if err.Type != ErrorTypeValidation {
		t.Errorf("Expected ErrorTypeValidation, got %v", err.Type)
	}
}

func TestDeploy_UpdateExistingFunction(t *testing.T) {
	// Create mock that simulates update (IsUpdate = true)
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			return &database.FunctionResult{
				ID:          1,
				Name:        name,
				Description: description,
				CreatedAt:   time.Now().Add(-24 * time.Hour), // Created yesterday
				UpdatedAt:   time.Now(),                       // Updated now
				IsUpdate:    true,                             // This is an update
			}, nil
		},
	}

	service := New(mockDB)

	// Create multipart form request
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("name", "existing-function")
	writer.WriteField("description", "updated description")
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	fileWriter.Write([]byte("updated binary data"))
	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	result, err := service.Deploy(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if !result.IsUpdate {
		t.Error("Expected IsUpdate to be true for existing function")
	}
}

