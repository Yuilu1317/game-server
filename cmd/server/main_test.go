package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	healthHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	contentType := recorder.Result().Header.Get("Content-Type")
	expectedContentType := "application/json"

	if contentType != expectedContentType {
		t.Errorf("expected Content-Type %s, got %s",
			expectedContentType, contentType)
	}

	body := recorder.Body.String()
	expectedBody := `{"status":"ok"}`

	if body != expectedBody {
		t.Errorf("expected body %q, got %q",
			expectedBody, body)
	}
}

func TestVersionHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	recorder := httptest.NewRecorder()

	versionHandler(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d",
			http.StatusOK, recorder.Code)
	}

	contentType := recorder.Result().Header.Get("Content-Type")
	expectedContentType := "application/json"

	if contentType != expectedContentType {
		t.Errorf("expected Content-Type %s, got %s",
			expectedContentType, contentType)
	}

	body := recorder.Body.String()
	expectedBody := `{"name":"game-server","version":"0.0.2"}`

	if body != expectedBody {
		t.Errorf("expected body %q, got %q",
			expectedBody, body)
	}
}
