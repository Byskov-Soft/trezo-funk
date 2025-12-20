// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - ProcessManagementService: Mocked (using interface-based mocking)

package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/processmanager"
)

// mockProcessManagementServiceForStatus is a mock implementation for status endpoint testing
type mockProcessManagementServiceForStatus struct {
	getProcessOverviewFunc func(ctx context.Context) ([]database.FunctionOverview, error)
}

func (m *mockProcessManagementServiceForStatus) GetProcessOverview(ctx context.Context) ([]database.FunctionOverview, error) {
	if m.getProcessOverviewFunc != nil {
		return m.getProcessOverviewFunc(ctx)
	}
	return nil, errors.New("mock not configured")
}

// Implement other interface methods (not used by Status handler, but required by interface)
func (m *mockProcessManagementServiceForStatus) DisableProcess(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
	return nil, errors.New("not implemented")
}

func (m *mockProcessManagementServiceForStatus) EnableProcess(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
	return nil, errors.New("not implemented")
}

func (m *mockProcessManagementServiceForStatus) StartProcess(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
	return nil, errors.New("not implemented")
}

func (m *mockProcessManagementServiceForStatus) StopProcess(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
	return nil, errors.New("not implemented")
}

func TestUnitStatus_Success(t *testing.T) {
	mockService := &mockProcessManagementServiceForStatus{
		getProcessOverviewFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return []database.FunctionOverview{
				{
					Name:      "test-function",
					IsProcess: true,
					ProcessStatus: &database.ProcessStatus{
						Enabled:      true,
						RestartCount: 0,
						Running:      false,
					},
				},
				{
					Name:      "regular-function",
					IsProcess: false,
				},
			}, nil
		},
	}

	handler := Status(mockService)
	
	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response StatusResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if len(response.Functions) != 2 {
		t.Errorf("Expected 2 functions, got %d", len(response.Functions))
	}

	if response.Functions[0].Name != "test-function" {
		t.Errorf("Expected first function name 'test-function', got '%s'", response.Functions[0].Name)
	}
	if !response.Functions[0].IsProcess {
		t.Error("Expected first function to be a process")
	}
	if response.Functions[0].ProcessStatus == nil {
		t.Error("Expected process status for first function")
	}
	if !response.Functions[0].ProcessStatus.Enabled {
		t.Error("Expected process to be enabled")
	}

	if response.Functions[1].Name != "regular-function" {
		t.Errorf("Expected second function name 'regular-function', got '%s'", response.Functions[1].Name)
	}
	if response.Functions[1].IsProcess {
		t.Error("Expected second function to not be a process")
	}
	if response.Functions[1].ProcessStatus != nil {
		t.Error("Expected no process status for second function")
	}
}

func TestUnitStatus_EmptyOverview(t *testing.T) {
	mockService := &mockProcessManagementServiceForStatus{
		getProcessOverviewFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return []database.FunctionOverview{}, nil
		},
	}

	handler := Status(mockService)
	
	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response StatusResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if len(response.Functions) != 0 {
		t.Errorf("Expected 0 functions, got %d", len(response.Functions))
	}
}

func TestUnitStatus_DatabaseError(t *testing.T) {
	mockService := &mockProcessManagementServiceForStatus{
		getProcessOverviewFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "Database",
				Message: "failed to get functions overview",
			}
		},
	}

	handler := Status(mockService)
	
	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}
}

func TestUnitStatus_SetsContentTypeHeader(t *testing.T) {
	mockService := &mockProcessManagementServiceForStatus{
		getProcessOverviewFunc: func(ctx context.Context) ([]database.FunctionOverview, error) {
			return []database.FunctionOverview{}, nil
		},
	}

	handler := Status(mockService)
	
	req := httptest.NewRequest("GET", "/api/status", nil)
	w := httptest.NewRecorder()
	
	handler(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

