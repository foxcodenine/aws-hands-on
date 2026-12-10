//go:build unit

package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecommendationHealth(t *testing.T) {
	// Arrange
	mux := NewRecommendationMux()
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	// Act
	mux.ServeHTTP(response, request)

	// Assert
	if response.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", response.Code, http.StatusOK)
	}

	contentType := response.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}

	body := response.Body.String()
	if body != `{"status":"ok"}` {
		t.Errorf("body = %q, want %s", body, `{"status":"ok"}`)
	}
}
