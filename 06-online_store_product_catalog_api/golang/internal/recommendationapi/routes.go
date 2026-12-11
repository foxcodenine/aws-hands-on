package recommendationapi

import (
	"net/http"

	"06-online_store_product_catalog_api/internal/repository"

	"github.com/go-chi/chi/v5"
)

// Routes registers the recommendations endpoints with their shared middleware.
func Routes(products repository.Store) http.Handler {
	handler := recommendationHandler{repo: products}
	router := chi.NewRouter()

	router.Use(withRequestID, logRequests)
	router.Get("/health", handler.health)
	router.Get("/recommendations/{id}", handler.getRecommendations)

	// ServeMux also handled HEAD for these routes.
	router.Head("/health", handler.health)
	router.Head("/recommendations/{id}", handler.getRecommendations)

	return router
}
