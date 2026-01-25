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

func TestUnitDeploy_Success(t *testing.T) {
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
			if len(envVars) != 2 || envVars["KEY"] != "value" || envVars["META_TYPE"] != "default" {
				t.Errorf("Expected env vars map with KEY=value and META_TYPE=default, got %v", envVars)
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
	_ = writer.WriteField("name", "test-function")
	_ = writer.WriteField("description", "test description")
	_ = writer.WriteField("env", `{"META_TYPE":"default","KEY":"value"}`)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte("binary data"))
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

func TestUnitDeploy_DatabaseError(t *testing.T) {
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
	_ = writer.WriteField("name", "test-function")
	_ = writer.WriteField("env", `{"META_TYPE":"default"}`)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte("binary data"))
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

func TestUnitDeploy_ValidationError(t *testing.T) {
	mockDB := &mockFunctionUpserter{}
	service := New(mockDB)

	// Create request with invalid name (too long - validation error, not parse error)
	// Name must be max 255 chars, so create a name with 256 chars
	longName := strings.Repeat("a", 256)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("name", longName) // Name too long will fail validation (max=255)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte("binary data"))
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

func TestUnitDeploy_UpdateExistingFunction(t *testing.T) {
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
	_ = writer.WriteField("name", "existing-function")
	_ = writer.WriteField("description", "updated description")
	_ = writer.WriteField("env", `{"META_TYPE":"default"}`)
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte("updated binary data"))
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

func TestUnitDeploy_LoginFunctionWithProcessTrue(t *testing.T) {
	// Create mock that should not be called
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			t.Error("UpsertFunction should not be called when validation fails")
			return nil, errors.New("should not be called")
		},
	}

	service := New(mockDB)

	// Create multipart form with auth-login function and META_TYPE=process
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "auth-login")
	_ = writer.WriteField("description", "Auth-login function")
	_ = writer.WriteField("env", `{"META_TYPE": "process"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should fail with validation error
	result, depErr := service.Deploy(context.Background(), req)
	if depErr == nil {
		t.Fatal("Expected error for auth-login function with META_TYPE=process")
	}
	if result != nil {
		t.Error("Expected nil result when deployment fails")
	}

	// Check error type and message
	if depErr.Type != ErrorTypeValidation {
		t.Errorf("Expected ErrorTypeValidation, got %v", depErr.Type)
	}
	if !strings.Contains(depErr.Message, "auth-login function cannot be deployed as a long-running process") {
		t.Errorf("Expected error message about auth-login function, got: %s", depErr.Message)
	}
}

func TestUnitDeploy_LoginFunctionWithoutProcessTrue(t *testing.T) {
	// Create mock that should be called successfully
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			if name != "auth-login" {
				t.Errorf("Expected name 'auth-login', got '%s'", name)
			}
			return &database.FunctionResult{
				ID:          1,
				Name:        "auth-login",
				Description: "Auth-login function",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				IsUpdate:    false,
			}, nil
		},
	}

	service := New(mockDB)

	// Create multipart form with auth-login function but without META_TYPE=process
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "auth-login")
	_ = writer.WriteField("description", "Auth-login function")
	_ = writer.WriteField("env", `{"META_TYPE": "default", "KEY": "value"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should succeed
	result, err := service.Deploy(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error for auth-login function without META_TYPE=process, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.Name != "auth-login" {
		t.Errorf("Expected name 'auth-login', got '%s'", result.Name)
	}
}

func TestUnitDeploy_SignUpFunctionWithProcessTrue(t *testing.T) {
	// Create mock that should not be called
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			t.Error("UpsertFunction should not be called when validation fails")
			return nil, errors.New("should not be called")
		},
	}

	service := New(mockDB)

	// Create multipart form with auth-sign-up function and META_TYPE=process
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "auth-sign-up")
	_ = writer.WriteField("description", "Auth-sign-up function")
	_ = writer.WriteField("env", `{"META_TYPE": "process"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should fail with validation error
	result, depErr := service.Deploy(context.Background(), req)
	if depErr == nil {
		t.Fatal("Expected error for auth-sign-up function with META_TYPE=process")
	}
	if result != nil {
		t.Error("Expected nil result when deployment fails")
	}

	// Check error type and message
	if depErr.Type != ErrorTypeValidation {
		t.Errorf("Expected ErrorTypeValidation, got %v", depErr.Type)
	}
	if !strings.Contains(depErr.Message, "auth-sign-up function cannot be deployed as a long-running process") {
		t.Errorf("Expected error message about auth-sign-up function, got: %s", depErr.Message)
	}
}

func TestUnitDeploy_SignUpFunctionWithoutProcessTrue(t *testing.T) {
	// Create mock that should be called successfully
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			if name != "auth-sign-up" {
				t.Errorf("Expected name 'auth-sign-up', got '%s'", name)
			}
			return &database.FunctionResult{
				ID:          1,
				Name:        "auth-sign-up",
				Description: "Auth-sign-up function",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				IsUpdate:    false,
			}, nil
		},
	}

	service := New(mockDB)

	// Create multipart form with auth-sign-up function but without META_TYPE=process
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "auth-sign-up")
	_ = writer.WriteField("description", "Auth-sign-up function")
	_ = writer.WriteField("env", `{"META_TYPE": "default", "KEY": "value"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should succeed
	result, err := service.Deploy(context.Background(), req)
	if err != nil {
		t.Fatalf("Expected no error for auth-sign-up function without META_TYPE=process, got %v", err)
	}
	if result == nil {
		t.Fatal("Expected non-nil result")
	}
	if result.Name != "auth-sign-up" {
		t.Errorf("Expected name 'auth-sign-up', got '%s'", result.Name)
	}
}

func TestUnitDeploy_MissingMetaType(t *testing.T) {
	// Create mock that should not be called
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			t.Error("UpsertFunction should not be called when validation fails")
			return nil, errors.New("should not be called")
		},
	}

	service := New(mockDB)

	// Create multipart form without META_TYPE
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "test-function")
	_ = writer.WriteField("description", "Test function")
	_ = writer.WriteField("env", `{"KEY": "value"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should fail with validation error
	result, depErr := service.Deploy(context.Background(), req)
	if depErr == nil {
		t.Fatal("Expected error for missing META_TYPE")
	}
	if result != nil {
		t.Error("Expected nil result when deployment fails")
	}

	// Check error type and message
	if depErr.Type != ErrorTypeValidation {
		t.Errorf("Expected ErrorTypeValidation, got %v", depErr.Type)
	}
	if !strings.Contains(depErr.Message, "META_TYPE is required") {
		t.Errorf("Expected error message about META_TYPE being required, got: %s", depErr.Message)
	}
}

func TestUnitDeploy_InvalidMetaType(t *testing.T) {
	// Create mock that should not be called
	mockDB := &mockFunctionUpserter{
		upsertFunc: func(ctx context.Context, name, description string, binary []byte, envVars map[string]string) (*database.FunctionResult, error) {
			t.Error("UpsertFunction should not be called when validation fails")
			return nil, errors.New("should not be called")
		},
	}

	service := New(mockDB)

	// Create multipart form with invalid META_TYPE
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	_ = writer.WriteField("name", "test-function")
	_ = writer.WriteField("description", "Test function")
	_ = writer.WriteField("env", `{"META_TYPE": "invalid"}`)

	// Create a dummy binary file
	fileWriter, _ := writer.CreateFormFile("file", "test.bin")
	_, _ = fileWriter.Write([]byte{0x7f, 0x45, 0x4c, 0x46}) // ELF magic bytes

	writer.Close()

	req := httptest.NewRequest("POST", "/api/deploy", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Deploy should fail with validation error
	result, depErr := service.Deploy(context.Background(), req)
	if depErr == nil {
		t.Fatal("Expected error for invalid META_TYPE")
	}
	if result != nil {
		t.Error("Expected nil result when deployment fails")
	}

	// Check error type and message
	if depErr.Type != ErrorTypeValidation {
		t.Errorf("Expected ErrorTypeValidation, got %v", depErr.Type)
	}
	if !strings.Contains(depErr.Message, "META_TYPE must be one of") {
		t.Errorf("Expected error message about invalid META_TYPE, got: %s", depErr.Message)
	}
}

