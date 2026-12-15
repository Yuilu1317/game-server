package router

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestNew verifies route registration and HTTP response behavior.
func TestNew(t *testing.T) {
	mux := New()

	// Define test cases with different request inputs and expected results.
	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "health",
			method:         http.MethodGet,
			path:           "/health",
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok"}`,
		},
		{
			name:           "version",
			method:         http.MethodGet,
			path:           "/version",
			expectedStatus: http.StatusOK,
			expectedBody:   `{"name":"game-server","version":"0.0.2"}`,
		},
		{
			name:           "health wrong method",
			method:         http.MethodPost,
			path:           "/health",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "version wrong method",
			method:         http.MethodPost,
			path:           "/version",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "unknown route",
			method:         http.MethodGet,
			path:           "/login",
			expectedStatus: http.StatusNotFound,
		},
	}

	// Run each test case as an independent subtest.
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()

			mux.ServeHTTP(recorder, req)

			if recorder.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d",
					tt.expectedStatus, recorder.Code)
			}

			// Verify the response body when one is explicitly expected.
			if tt.expectedBody != "" {
				if recorder.Body.String() != tt.expectedBody {
					t.Errorf("expected body %q, got %q",
						tt.expectedBody, recorder.Body.String())
				}
			}
		})
	}
}
