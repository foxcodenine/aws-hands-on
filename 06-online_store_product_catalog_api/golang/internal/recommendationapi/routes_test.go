//go:build unit

package recommendationapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/google/uuid"
)

func TestRecommendationHealth(t *testing.T) {
	// Arrange
	handler := Routes(nil)
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(response, request)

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

// ----

func TestRecommendationsReturnAnotherProductFromTheSameCategory(t *testing.T) {
	products := requestRecommendations(t, "prod_001")

	if len(products) != 1 {
		t.Fatalf("got %d recommendations, want 1", len(products))
	}

	if products[0].ID != "prod_002" {
		t.Errorf("recommended product = %q, want prod_002", products[0].ID)
	}
}

// ----

func TestRecommendationsReturnEmptyArrayWhenNoOtherProductMatches(t *testing.T) {
	// The mug is the only product in the Home category.
	products := requestRecommendations(t, "prod_003")

	if len(products) != 0 {
		t.Errorf("got %d recommendations, want 0", len(products))
	}
}

// ----

func requestRecommendations(t *testing.T, productID string) []models.Product {
	t.Helper()

	repo := repository.NewMemoryProductRepository()
	handler := Routes(repo)
	request := httptest.NewRequest(http.MethodGet, "/recommendations/"+productID, nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	// A pointer lets us distinguish a missing count from an explicit zero.
	var body struct {
		Count           *int             `json:"count"`
		Recommendations []models.Product `json:"recommendations"`
	}
	err := json.Unmarshal(response.Body.Bytes(), &body)

	if err != nil {
		t.Fatalf("decode recommendations: %v", err)
	}

	if body.Recommendations == nil {
		t.Fatal("expected recommendations to be a JSON array")
	}

	if body.Count == nil {
		t.Fatal("expected a numeric count")
	}

	if *body.Count != len(body.Recommendations) {
		t.Errorf("count = %d, got %d recommendations", *body.Count, len(body.Recommendations))
	}

	return body.Recommendations
}

// ----

func TestRecommendationRoutesSupportHEAD(t *testing.T) {
	handler := Routes(repository.NewMemoryProductRepository())
	for _, path := range []string{"/health", "/recommendations/prod_001"} {
		request := httptest.NewRequest(http.MethodHead, path, nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		if response.Code != http.StatusOK {
			t.Errorf("HEAD %s: status = %d, want %d", path, response.Code, http.StatusOK)
		}
	}
}

// ----

func TestRecommendationsReturnAndLogTheSameRequestID(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	handler := Routes(repo)

	var logOutput bytes.Buffer
	previousLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logOutput, nil)))
	t.Cleanup(func() {
		slog.SetDefault(previousLogger)
	})

	cases := []struct {
		name    string
		traceID string
	}{
		{name: "load balancer request", traceID: "Root=1-67891233-abcdef012345678912345678"},
		{name: "local request"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			logOutput.Reset()

			request := httptest.NewRequest(http.MethodGet, "/recommendations/prod_999", nil)
			if test.traceID != "" {
				request.Header.Set("X-Amzn-Trace-Id", test.traceID)
			}
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
			}

			var body struct {
				Error struct {
					Code      string `json:"code"`
					Message   string `json:"message"`
					RequestID string `json:"request_id"`
				} `json:"error"`
			}
			err := json.Unmarshal(response.Body.Bytes(), &body)

			if err != nil {
				t.Fatalf("decode error response: %v", err)
			}

			if body.Error.Code != "not_found" || body.Error.Message != "Product not found" {
				t.Errorf("error = %+v, want not_found with message Product not found", body.Error)
			}

			var requestLog struct {
				Status    int    `json:"status"`
				RequestID string `json:"request_id"`
			}
			err = json.Unmarshal(logOutput.Bytes(), &requestLog)

			if err != nil {
				t.Fatalf("decode request log: %v", err)
			}

			if requestLog.Status != response.Code || requestLog.RequestID != body.Error.RequestID {
				t.Errorf("log = %+v, want status %d and request_id %q", requestLog, response.Code, body.Error.RequestID)
			}

			if test.traceID != "" {
				if body.Error.RequestID != test.traceID {
					t.Errorf("request_id = %q, want %q", body.Error.RequestID, test.traceID)
				}
				return
			}

			_, err = uuid.Parse(body.Error.RequestID)

			if err != nil {
				t.Errorf("request_id = %q, want a generated UUID", body.Error.RequestID)
			}
		})
	}
}
