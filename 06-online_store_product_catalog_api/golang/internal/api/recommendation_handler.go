package api

import (
	"context"
	"encoding/json"
	"net/http"

	"06-online_store_product_catalog_api/internal/recommend"

	"github.com/google/uuid"
)

// RecommendationHandler uses the product repository to serve recommendations.
type RecommendationHandler struct {
	repo ProductStore
}

// ----

// NewRecommendationMux matches HTTP requests to handlers for the recommendations service.
// Wrap the router with WithRecommendationRequestID to give each request an ID.
func NewRecommendationMux(repo ProductStore) *http.ServeMux {
	handler := RecommendationHandler{repo: repo}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", recommendationHealth)
	mux.HandleFunc("GET /recommendations/{id}", handler.getRecommendations)
	return mux
}

// ----

type recommendationRequestIDKey struct{}

// WithRecommendationRequestID stores one ID in the request context before routing.
func WithRecommendationRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Local requests get a UUID when the load balancer header is missing.
		requestID := r.Header.Get("X-Amzn-Trace-Id")
		if requestID == "" {
			requestID = uuid.NewString()
		}

		ctx := context.WithValue(r.Context(), recommendationRequestIDKey{}, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ----

// RecommendationRequestID reads the ID stored by WithRecommendationRequestID.
func RecommendationRequestID(ctx context.Context) string {
	requestID, _ := ctx.Value(recommendationRequestIDKey{}).(string)
	return requestID
}

// ----

// recommendationHealth tells the load balancer that the HTTP server can answer.
func recommendationHealth(w http.ResponseWriter, _ *http.Request) {
	writeRecommendationJSON(w, http.StatusOK, []byte(`{"status":"ok"}`))
}

// ----

func (handler RecommendationHandler) getRecommendations(w http.ResponseWriter, r *http.Request) {
	requestID := RecommendationRequestID(r.Context())

	// Step 1. Read the product ID from the URL and look up that product.
	productID := r.PathValue("id")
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

	// Step 3. Apply the recommendation rule and send the resulting list.
	recommendations := recommend.ForProduct(product, categoryProducts)
	body, err := json.Marshal(recommendations)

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
