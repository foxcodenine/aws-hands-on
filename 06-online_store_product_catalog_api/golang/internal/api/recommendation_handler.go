package api

import "net/http"

// NewRecommendationMux matches HTTP requests to handlers for the recommendations service.
func NewRecommendationMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", recommendationHealth)
	return mux
}

// ----

// recommendationHealth tells the load balancer that the HTTP server can answer.
func recommendationHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}
