//go:build unit

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
)

func TestRecommendationHealth(t *testing.T) {
	// Arrange
	mux := NewRecommendationMux(nil)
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

// ----

func TestRecommendationsReturnAnotherProductFromTheSameCategory(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	mux := NewRecommendationMux(repo)
	request := httptest.NewRequest(http.MethodGet, "/recommendations/prod_001", nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	var products []models.Product
	err := json.Unmarshal(response.Body.Bytes(), &products)

	if err != nil {
		t.Fatalf("decode recommendations: %v", err)
	}

	if len(products) != 1 {
		t.Fatalf("got %d recommendations, want 1", len(products))
	}

	if products[0].ID != "prod_002" {
		t.Errorf("recommended product = %q, want prod_002", products[0].ID)
	}
}

// ----

func TestRecommendationsReturn404ForAMissingProduct(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	mux := NewRecommendationMux(repo)
	request := httptest.NewRequest(http.MethodGet, "/recommendations/prod_999", nil)
	response := httptest.NewRecorder()

	mux.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	err := json.Unmarshal(response.Body.Bytes(), &body)

	if err != nil {
		t.Fatalf("decode error response: %v", err)
	}

	if body.Error.Code != "not_found" || body.Error.Message != "Product not found" {
		t.Errorf("error = %+v, want not_found with message Product not found", body.Error)
	}
}
