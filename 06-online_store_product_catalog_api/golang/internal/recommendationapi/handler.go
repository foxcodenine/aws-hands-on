package recommendationapi

import (
	"encoding/json"
	"net/http"

	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/recommend"
	"06-online_store_product_catalog_api/internal/repository"

	"github.com/go-chi/chi/v5"
)

const (
	codeNotFound      = "not_found"
	codeInternalError = "internal_error"
)

type recommendationHandler struct {
	repo repository.Store
}

type recommendationsResponse struct {
	Count           int              `json:"count"`
	Recommendations []models.Product `json:"recommendations"`
}

// ----

// health tells the load balancer that the HTTP server can answer.
func (handler recommendationHandler) health(w http.ResponseWriter, _ *http.Request) {
	writeRecommendationJSON(w, http.StatusOK, []byte(`{"status":"ok"}`))
}

// ----

func (handler recommendationHandler) getRecommendations(w http.ResponseWriter, r *http.Request) {
	requestID := requestIDFromContext(r.Context())

	// Step 1. Read the product ID from the URL and look up that product.
	productID := chi.URLParam(r, "id")
	product, found, err := handler.repo.GetProduct(r.Context(), productID)

	if err != nil {
		writeRecommendationError(w, http.StatusInternalServerError, codeInternalError, "Internal server error", requestID)
		return
	}

	if !found {
		writeRecommendationError(w, http.StatusNotFound, codeNotFound, "Product not found", requestID)
		return
	}

	// Step 2. Fetch the products in the same category.
	categoryProducts, err := handler.repo.GetProductsByCategory(r.Context(), product.Category)

	if err != nil {
		writeRecommendationError(w, http.StatusInternalServerError, codeInternalError, "Internal server error", requestID)
		return
	}

	// Step 3. Count only the products selected for this response.
	recommendations := recommend.ForProduct(product, categoryProducts)
	response := recommendationsResponse{
		Count:           len(recommendations),
		Recommendations: recommendations,
	}

	body, err := json.Marshal(response)

	if err != nil {
		writeRecommendationError(w, http.StatusInternalServerError, codeInternalError, "Internal server error", requestID)
		return
	}

	writeRecommendationJSON(w, http.StatusOK, body)
}

// ----

// writeRecommendationError uses the catalog API's JSON error shape.
func writeRecommendationError(w http.ResponseWriter, status int, code, message, requestID string) {
	details := map[string]string{
		"code":       code,
		"message":    message,
		"request_id": requestID,
	}
	// This response only contains strings, so it can always be encoded as JSON.
	body, _ := json.Marshal(map[string]map[string]string{"error": details})
	writeRecommendationJSON(w, status, body)
}

// ----

// writeRecommendationJSON sends an already encoded JSON body.
func writeRecommendationJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
