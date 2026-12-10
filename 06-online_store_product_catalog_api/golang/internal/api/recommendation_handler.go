package api

import (
	"encoding/json"
	"net/http"

	"06-online_store_product_catalog_api/internal/recommend"
)

// RecommendationHandler uses the product repository to serve recommendations.
type RecommendationHandler struct {
	repo ProductStore
}

// ----

// NewRecommendationMux matches HTTP requests to handlers for the recommendations service.
func NewRecommendationMux(repo ProductStore) *http.ServeMux {
	handler := RecommendationHandler{repo: repo}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", recommendationHealth)
	mux.HandleFunc("GET /recommendations/{id}", handler.getRecommendations)
	return mux
}

// ----

// recommendationHealth tells the load balancer that the HTTP server can answer.
func recommendationHealth(w http.ResponseWriter, _ *http.Request) {
	writeRecommendationJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ----

func (handler RecommendationHandler) getRecommendations(w http.ResponseWriter, r *http.Request) {
	// Step 1. Read the product ID from the URL and look up that product.
	productID := r.PathValue("id")
	product, found, err := handler.repo.GetProduct(r.Context(), productID)

	if err != nil {
		writeRecommendationError(w, http.StatusInternalServerError, codeInternalError, "Internal server error")
		return
	}

	if !found {
		writeRecommendationError(w, http.StatusNotFound, codeNotFound, "Product not found")
		return
	}

	// Step 2. Fetch the products in the same category.
	categoryProducts, err := handler.repo.GetProductsByCategory(r.Context(), product.Category)

	if err != nil {
		writeRecommendationError(w, http.StatusInternalServerError, codeInternalError, "Internal server error")
		return
	}

	// Step 3. Apply the recommendation rule and send the resulting list.
	recommendations := recommend.ForProduct(product, categoryProducts)
	writeRecommendationJSON(w, http.StatusOK, recommendations)
}

// ----

// writeRecommendationError uses the catalog API's JSON error shape.
func writeRecommendationError(w http.ResponseWriter, status int, code, message string) {
	details := map[string]string{
		"code":    code,
		"message": message,
	}
	writeRecommendationJSON(w, status, map[string]any{"error": details})
}

// ----

// writeRecommendationJSON encodes the response before sending its status to the client.
func writeRecommendationJSON(w http.ResponseWriter, status int, body any) {
	data, err := json.Marshal(body)

	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(data)
}
