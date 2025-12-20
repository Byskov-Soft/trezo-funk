package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"trezo-funk/internal/server/service/deleter"
	"trezo-funk/internal/server/service/deployer"
	"trezo-funk/internal/server/service/processmanager"
)

func TestUnitHandleDeploymentError(t *testing.T) {
	tests := []struct {
		name       string
		err        *deployer.DeploymentError
		wantStatus int
	}{
		{
			name:       "parse error",
			err:        &deployer.DeploymentError{Type: deployer.ErrorTypeParse, Message: "parse failed"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "validation error",
			err:        &deployer.DeploymentError{Type: deployer.ErrorTypeValidation, Message: "validation failed"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "database error",
			err:        &deployer.DeploymentError{Type: deployer.ErrorTypeDatabase, Message: "db failed"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "process error",
			err:        &deployer.DeploymentError{Type: deployer.ErrorTypeProcess, Message: "process failed"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unknown error",
			err:        &deployer.DeploymentError{Type: deployer.ErrorType(999), Message: "unknown"},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			HandleDeploymentError(w, tt.err)

			if w.Code != tt.wantStatus {
				t.Errorf("HandleDeploymentError() status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestUnitHandleDeletionError(t *testing.T) {
	tests := []struct {
		name       string
		err        *deleter.DeletionError
		wantStatus int
	}{
		{
			name:       "database error",
			err:        &deleter.DeletionError{Type: "Database", Message: "db failed"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unknown error",
			err:        &deleter.DeletionError{Type: "Unknown", Message: "unknown"},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			HandleDeletionError(w, tt.err)

			if w.Code != tt.wantStatus {
				t.Errorf("HandleDeletionError() status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

func TestUnitHandleProcessManagementError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "not found error",
			err:        &processmanager.ProcessManagementError{Type: "NotFound", Message: "not found"},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid operation error",
			err:        &processmanager.ProcessManagementError{Type: "InvalidOperation", Message: "invalid"},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "database error",
			err:        &processmanager.ProcessManagementError{Type: "Database", Message: "db failed"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "process error",
			err:        &processmanager.ProcessManagementError{Type: "Process", Message: "process failed"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "unknown error",
			err:        &processmanager.ProcessManagementError{Type: "Unknown", Message: "unknown"},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:       "non-ProcessManagementError",
			err:        &testError{message: "test"},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			HandleProcessManagementError(w, tt.err)

			if w.Code != tt.wantStatus {
				t.Errorf("HandleProcessManagementError() status = %v, want %v", w.Code, tt.wantStatus)
			}
		})
	}
}

type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}

