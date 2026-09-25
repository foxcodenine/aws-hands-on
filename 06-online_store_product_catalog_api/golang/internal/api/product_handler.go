// Package api holds the Lambda handlers behind the API Gateway routes.
package api

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// ProductStore is what the handlers need from wherever the products live. Both
// the in-memory repository (the tests) and the DynamoDB one (the Lambdas) have
// these three methods, so the handlers work with either without knowing which.
type ProductStore interface {
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error)
}

// ---------------------------------------------------------------------

// ProductHandler has one method per route. Each Lambda in cmd/ builds it once
// at cold start, then points lambda.Start at the one method its route needs.
type ProductHandler struct {
	Repo ProductStore
}

// ---------------------------------------------------------------------

func NewProductHandler(repo ProductStore) ProductHandler {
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

	// Step 2: look the product up. "Not found" (ok is false) and "the lookup
	// failed" (err) are different answers, so they're checked separately.
	product, ok, err := h.Repo.GetProduct(ctx, id)
	if err != nil {
		return fail("failed to get product", err)
	}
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

	var products []models.Product
	var err error

	if category == "" {
		products, err = h.Repo.GetAllProducts(ctx)
	} else {
		products, err = h.Repo.GetProductsByCategory(ctx, category)
	}

	if err != nil {
		return fail("failed to list products", err)
	}

	return respond(http.StatusOK, products)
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
