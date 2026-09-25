// Package api holds the Lambda handlers behind the API Gateway routes.
package api

import (
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// ProductHandler has one method per route. Each Lambda in cmd/ builds it once
// at cold start, then points lambda.Start at the one method its route needs.
type ProductHandler struct {
	Repo *repository.ProductRepository
}

// ---------------------------------------------------------------------

func NewProductHandler(repo *repository.ProductRepository) ProductHandler {
	return ProductHandler{Repo: repo}
}

// ---------------------------------------------------------------------

// Get serves GET /products/{id}.
func (h *ProductHandler) Get(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Step 1: the id comes from the URL. This key must match the {id}
	// placeholder in the API Gateway route.
	id := req.PathParameters["id"]
	if id == "" {
		return reject(http.StatusBadRequest, "Product ID required")
	}

	// Step 2: look the product up.
	product, ok := h.Repo.GetProduct(id)
	if !ok {
		return reject(http.StatusNotFound, "Product not found")
	}

	return respond(http.StatusOK, product)
}

// ---------------------------------------------------------------------

// Query serves GET /products, and GET /products?category=Electronics to filter.
func (h *ProductHandler) Query(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Query string values arrive already split out, like path parameters. A
	// missing ?category= reads as "", the same as a missing path parameter.
	category := req.QueryStringParameters["category"]

	if category == "" {
		return respond(http.StatusOK, h.Repo.GetAllProducts())
	}

	return respond(http.StatusOK, h.Repo.GetProductsByCategory(category))
}

// ---------------------------------------------------------------------

// Insert serves POST /products. A placeholder, exactly as in the course:
// creating products needs real storage, which comes with DynamoDB in a later
// lesson. 501 Not Implemented says "not built yet", not "you sent it wrong".
func (h *ProductHandler) Insert(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return respond(http.StatusNotImplemented, map[string]string{
		"error":   "NotImplementedError",
		"message": "POST /products is implemented in the data module of this learning plan",
	})
}

// ---------------------------------------------------------------------

// Update serves PUT /products/{id}. A placeholder, like Insert.
func (h *ProductHandler) Update(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	return respond(http.StatusNotImplemented, map[string]string{
		"error":   "NotImplementedError",
		"message": "PUT /products/{id} is implemented in the data module of this learning plan",
	})
}
