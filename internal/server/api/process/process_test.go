// Mocking strategy:
// - HTTP requests: Synthetic (using httptest for isolated HTTP testing)
// - ProcessManagementService: Mocked (using interface-based mocking)

package process

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"trezo-funk/internal/database"
	"trezo-funk/internal/server/service/processmanager"

	"github.com/go-chi/chi/v5"
)

// mockProcessManagementService is a mock implementation of ProcessManagementServiceInterface
type mockProcessManagementService struct {
	disableProcessFunc func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error)
	enableProcessFunc  func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error)
	startProcessFunc   func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error)
	stopProcessFunc    func(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error)
	getProcessOverviewFunc func(ctx context.Context) ([]database.FunctionOverview, error)
}

func (m *mockProcessManagementService) DisableProcess(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
	if m.disableProcessFunc != nil {
		return m.disableProcessFunc(ctx, functionName)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManagementService) EnableProcess(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
	if m.enableProcessFunc != nil {
		return m.enableProcessFunc(ctx, functionName)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManagementService) StartProcess(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
	if m.startProcessFunc != nil {
		return m.startProcessFunc(ctx, functionName)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManagementService) StopProcess(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
	if m.stopProcessFunc != nil {
		return m.stopProcessFunc(ctx, functionName)
	}
	return nil, errors.New("mock not configured")
}

func (m *mockProcessManagementService) GetProcessOverview(ctx context.Context) ([]database.FunctionOverview, error) {
	if m.getProcessOverviewFunc != nil {
		return m.getProcessOverviewFunc(ctx)
	}
	return nil, errors.New("mock not configured")
}

// createTestRequest creates a request for testing process handlers
func createTestRequest(method, path string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	return req
}

// ============================================================================
// ProcessDisable Tests
// ============================================================================

func TestUnitProcessDisable_Success(t *testing.T) {
	mockService := &mockProcessManagementService{
		disableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return &processmanager.ProcessResult{
				FunctionName: functionName,
				Success:      true,
				Message:      "process disabled successfully",
			}, nil
		},
	}

	handler := ProcessDisable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/disable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/disable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response processmanager.ProcessResult
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response.FunctionName != "test-function" {
		t.Errorf("Expected function name 'test-function', got '%s'", response.FunctionName)
	}
	if !response.Success {
		t.Error("Expected success to be true")
	}
}

func TestUnitProcessDisable_EmptyFunctionName(t *testing.T) {
	mockService := &mockProcessManagementService{}

	handler := ProcessDisable(mockService)
	
	req := createTestRequest("POST", "/api/process//disable")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessDisable_FunctionNotFound(t *testing.T) {
	mockService := &mockProcessManagementService{
		disableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "NotFound",
				Message: "function not found: test-function",
			}
		},
	}

	handler := ProcessDisable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/disable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/disable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}
}

func TestUnitProcessDisable_DatabaseError(t *testing.T) {
	mockService := &mockProcessManagementService{
		disableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "Database",
				Message: "failed to disable process",
			}
		},
	}

	handler := ProcessDisable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/disable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/disable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}
}

func TestUnitProcessDisable_InvalidOperation(t *testing.T) {
	mockService := &mockProcessManagementService{
		disableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "InvalidOperation",
				Message: "function is not a process",
			}
		},
	}

	handler := ProcessDisable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/disable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/disable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

// ============================================================================
// ProcessEnable Tests
// ============================================================================

func TestUnitProcessEnable_Success(t *testing.T) {
	mockService := &mockProcessManagementService{
		enableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return &processmanager.ProcessResult{
				FunctionName: functionName,
				Success:      true,
				Message:      "process enabled successfully",
			}, nil
		},
	}

	handler := ProcessEnable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/enable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/enable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response processmanager.ProcessResult
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response.FunctionName != "test-function" {
		t.Errorf("Expected function name 'test-function', got '%s'", response.FunctionName)
	}
	if !response.Success {
		t.Error("Expected success to be true")
	}
}

func TestUnitProcessEnable_EmptyFunctionName(t *testing.T) {
	mockService := &mockProcessManagementService{}

	handler := ProcessEnable(mockService)
	
	req := createTestRequest("POST", "/api/process//enable")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessEnable_FunctionNotFound(t *testing.T) {
	mockService := &mockProcessManagementService{
		enableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "NotFound",
				Message: "function not found: test-function",
			}
		},
	}

	handler := ProcessEnable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/enable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/enable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}
}

func TestUnitProcessEnable_DatabaseError(t *testing.T) {
	mockService := &mockProcessManagementService{
		enableProcessFunc: func(ctx context.Context, functionName string) (*processmanager.ProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "Database",
				Message: "failed to enable process",
			}
		},
	}

	handler := ProcessEnable(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/enable", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/enable")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}
}

// ============================================================================
// ProcessStart Tests
// ============================================================================

func TestUnitProcessStart_Success(t *testing.T) {
	mockService := &mockProcessManagementService{
		startProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
			return &processmanager.StartProcessResult{
				FunctionName: functionName,
				Started:      true,
				Message:      "process started successfully",
			}, nil
		},
	}

	handler := ProcessStart(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/start", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/start")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response processmanager.StartProcessResult
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response.FunctionName != "test-function" {
		t.Errorf("Expected function name 'test-function', got '%s'", response.FunctionName)
	}
	if !response.Started {
		t.Error("Expected started to be true")
	}
}

func TestUnitProcessStart_EmptyFunctionName(t *testing.T) {
	mockService := &mockProcessManagementService{}

	handler := ProcessStart(mockService)
	
	req := createTestRequest("POST", "/api/process//start")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessStart_FunctionNotFound(t *testing.T) {
	mockService := &mockProcessManagementService{
		startProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "NotFound",
				Message: "function not found: test-function",
			}
		},
	}

	handler := ProcessStart(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/start", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/start")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}
}

func TestUnitProcessStart_InvalidOperation_AlreadyRunning(t *testing.T) {
	mockService := &mockProcessManagementService{
		startProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "InvalidOperation",
				Message: "process for function 'test-function' is already running (PID: 1234)",
			}
		},
	}

	handler := ProcessStart(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/start", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/start")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessStart_InvalidOperation_Disabled(t *testing.T) {
	mockService := &mockProcessManagementService{
		startProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "InvalidOperation",
				Message: "process for function 'test-function' is disabled and cannot be started",
			}
		},
	}

	handler := ProcessStart(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/start", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/start")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessStart_ProcessError(t *testing.T) {
	mockService := &mockProcessManagementService{
		startProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StartProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "Process",
				Message: "failed to start process",
			}
		},
	}

	handler := ProcessStart(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/start", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/start")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}
}

// ============================================================================
// ProcessStop Tests
// ============================================================================

func TestUnitProcessStop_Success(t *testing.T) {
	mockService := &mockProcessManagementService{
		stopProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
			return &processmanager.StopProcessResult{
				FunctionName: functionName,
				Stopped:      true,
				Message:      "process stopped successfully",
			}, nil
		},
	}

	handler := ProcessStop(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/stop", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/stop")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status code 200, got %d", w.Code)
	}

	var response processmanager.StopProcessResult
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	if response.FunctionName != "test-function" {
		t.Errorf("Expected function name 'test-function', got '%s'", response.FunctionName)
	}
	if !response.Stopped {
		t.Error("Expected stopped to be true")
	}
}

func TestUnitProcessStop_EmptyFunctionName(t *testing.T) {
	mockService := &mockProcessManagementService{}

	handler := ProcessStop(mockService)
	
	req := createTestRequest("POST", "/api/process//stop")
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("function-name", "")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	
	w := httptest.NewRecorder()
	
	handler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessStop_FunctionNotFound(t *testing.T) {
	mockService := &mockProcessManagementService{
		stopProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "NotFound",
				Message: "function not found: test-function",
			}
		},
	}

	handler := ProcessStop(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/stop", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/stop")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status code 404, got %d", w.Code)
	}
}

func TestUnitProcessStop_InvalidOperation_NotRunning(t *testing.T) {
	mockService := &mockProcessManagementService{
		stopProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "InvalidOperation",
				Message: "process for function 'test-function' is not running",
			}
		},
	}

	handler := ProcessStop(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/stop", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/stop")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status code 400, got %d", w.Code)
	}
}

func TestUnitProcessStop_ProcessError(t *testing.T) {
	mockService := &mockProcessManagementService{
		stopProcessFunc: func(ctx context.Context, functionName string) (*processmanager.StopProcessResult, error) {
			return nil, &processmanager.ProcessManagementError{
				Type:    "Process",
				Message: "failed to stop process",
			}
		},
	}

	handler := ProcessStop(mockService)
	
	r := chi.NewRouter()
	r.Post("/api/process/{function-name}/stop", handler)
	
	req := createTestRequest("POST", "/api/process/test-function/stop")
	w := httptest.NewRecorder()
	
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status code 500, got %d", w.Code)
	}
}

