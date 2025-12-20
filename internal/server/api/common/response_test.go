package common

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnitRespondJSON(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		data       interface{}
		wantStatus int
		wantBody   interface{}
	}{
		{
			name:       "success with map",
			statusCode: http.StatusOK,
			data:       map[string]string{"message": "success"},
			wantStatus: http.StatusOK,
			wantBody:   map[string]string{"message": "success"},
		},
		{
			name:       "created with struct",
			statusCode: http.StatusCreated,
			data:       struct{ ID int }{ID: 123},
			wantStatus: http.StatusCreated,
			wantBody:   map[string]interface{}{"id": float64(123)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			RespondJSON(w, tt.statusCode, tt.data)

			if w.Code != tt.wantStatus {
				t.Errorf("RespondJSON() status = %v, want %v", w.Code, tt.wantStatus)
			}

			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("RespondJSON() Content-Type = %v, want application/json", contentType)
			}

			var got map[string]interface{}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Errorf("RespondJSON() body is not valid JSON: %v", err)
			}
		})
	}
}

func TestUnitRespondSuccess(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"message": "ok"}
	RespondSuccess(w, http.StatusOK, data)

	if w.Code != http.StatusOK {
		t.Errorf("RespondSuccess() status = %v, want %v", w.Code, http.StatusOK)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("RespondSuccess() Content-Type = %v, want application/json", contentType)
	}
}

