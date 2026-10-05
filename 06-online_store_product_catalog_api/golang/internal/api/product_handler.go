// Package api holds the Lambda handlers behind the API Gateway routes.
package api

import (
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
	"06-online_store_product_catalog_api/internal/storage"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
)

// ProductStore is what the handlers need from wherever the products live. Both
// the in-memory repository (the tests) and the DynamoDB one (the Lambdas) have
// these methods, so the handlers work with either without knowing which.
type ProductStore interface {
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error)
	InsertProduct(ctx context.Context, product models.Product) error
	UpdateProduct(ctx context.Context, product models.Product) (models.Product, error)
}

// ---------------------------------------------------------------------

// ImageSigner is what the photo routes need to make signed links. The real one
// is *storage.Presigner, which already has both methods; the tests use a plain
// struct that returns a fixed link or an error.
type ImageSigner interface {
	UploadURL(ctx context.Context, key string) (string, error)
	DownloadURL(ctx context.Context, key string) (string, error)
}

// ---------------------------------------------------------------------

// ProductHandler has one method per route. Each Lambda in cmd/ builds it once
// at cold start, then points lambda.Start at the one method its route needs.
type ProductHandler struct {
	Repo   ProductStore
	Signer ImageSigner // only set in the Lambdas that serve photo routes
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
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: look the product up. "Not found" (ok is false) and "the lookup
	// failed" (err) are different answers, so they're checked separately.
	product, ok, err := h.Repo.GetProduct(ctx, id)

	if err != nil {
		return fail(ctx, "get_product", id, err)
	}

	if !ok {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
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
		return fail(ctx, "query_products", "", err)
	}

	return respond(http.StatusOK, products)
}

// ---------------------------------------------------------------------

// Insert serves POST /products: check the body, then store it as a new product.
func (h *ProductHandler) Insert(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Step 1: the body must be valid JSON.
	var body map[string]any
	err := json.Unmarshal([]byte(req.Body), &body)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	// Step 2: the client may not choose the id - the server does.
	_, hasID := body["id"]

	if hasID {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product id is not allowed")
	}

	// Step 3: read the four fields we accept, and check the course's rules.
	// This can still fail where step 1 didn't: a field of the wrong type, like
	// "price": "cheap", is valid JSON but can't go into a float64.
	var input models.ProductInput
	err = json.Unmarshal([]byte(req.Body), &input)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	problems := input.Validate()

	if len(problems) > 0 {
		return rejectValidation(ctx, problems)
	}

	// Step 4: build the product. The id and the audit fields come from the
	// server, never from the client.
	now := time.Now().UTC().Format(time.RFC3339)
	caller := callerARN(req)

	product := models.Product{
		ID:          uuid.NewString(),
		Title:       input.Title,
		Category:    input.Category,
		Description: input.Description,
		Price:       input.Price,
		Version:     1,
		CreatedAt:   now,
		CreatedBy:   caller,
		UpdatedAt:   now,
		UpdatedBy:   caller,
	}

	// Step 5: store it. If the id is somehow taken already, the product is
	// refused, not written over the old one.
	err = h.Repo.InsertProduct(ctx, product)

	if errors.Is(err, repository.ErrProductExists) {
		return reject(ctx, http.StatusConflict, codeConflict, "Product already exists")
	}

	if err != nil {
		return fail(ctx, "insert_product", product.ID, err)
	}

	// 201 Created, not 200: a new product exists now.
	return respond(http.StatusCreated, product)
}

// ---------------------------------------------------------------------

// callerARN is who sent the request, for the audit fields. The API has no
// authorization yet, so API Gateway doesn't know - the course's "unknown".
func callerARN(req events.APIGatewayProxyRequest) string {
	arn := req.RequestContext.Identity.UserArn

	if arn == "" {
		return "unknown"
	}

	return arn
}

// ---------------------------------------------------------------------

// Update serves PUT /products/{id}: check the body, then change that product.
func (h *ProductHandler) Update(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Step 1: the id comes from the URL, not the body.
	id := req.PathParameters["id"]

	if id == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: read the four fields and check the course's rules - the same
	// checks as a POST.
	var input models.ProductInput
	err := json.Unmarshal([]byte(req.Body), &input)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	problems := input.Validate()

	if len(problems) > 0 {
		return rejectValidation(ctx, problems)
	}

	// Step 3: the version the client last read. Without it, the update can't
	// tell whether someone else changed the product in the meantime.
	if input.Version < 1 {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "version is required: send the version you last read")
	}

	// Step 4: the new values, plus who changed it and when.
	product := models.Product{
		ID:          id,
		Title:       input.Title,
		Category:    input.Category,
		Description: input.Description,
		Price:       input.Price,
		Version:     input.Version,
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		UpdatedBy:   callerARN(req),
	}

	// Step 5: store it. A PUT never creates a product, so a missing id is 404;
	// a stale version is 409, and the client should reload and try again.
	updated, err := h.Repo.UpdateProduct(ctx, product)

	if errors.Is(err, repository.ErrProductNotFound) {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	if errors.Is(err, repository.ErrVersionConflict) {
		return reject(ctx, http.StatusConflict, codeConflict, "Product was modified by another user. Please refresh and try again.")
	}

	if err != nil {
		return fail(ctx, "update_product", id, err)
	}

	return respond(http.StatusOK, updated)
}

// ---------------------------------------------------------------------

// uploadURLAnswer is the 200 body of POST /products/{id}/upload-url.
type uploadURLAnswer struct {
	UploadURL   string `json:"upload_url"`
	ObjectKey   string `json:"object_key"`
	ContentType string `json:"content_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// ---------------------------------------------------------------------

// UploadURL serves POST /products/{id}/upload-url: a signed link the client
// uploads the product's photo to, straight to S3. The photo never passes
// through Lambda. Needs h.Signer to be set.
func (h *ProductHandler) UploadURL(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// Step 1: the id comes from the URL.
	id := req.PathParameters["id"]

	if id == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: only a real product gets a link. Making a link never asks S3
	// anything, so this lookup is the only check that the product exists.
	_, ok, err := h.Repo.GetProduct(ctx, id)

	if err != nil {
		return fail(ctx, "upload_url", id, err)
	}

	if !ok {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	// Step 3: sign a link for this product's photo.
	key := storage.ImageKey(id)
	url, err := h.Signer.UploadURL(ctx, key)

	if err != nil {
		return fail(ctx, "upload_url", id, err)
	}

	// Step 4: the link, plus the Content-Type the client must send with the
	// upload - S3 refuses it without exactly that header.
	answer := uploadURLAnswer{
		UploadURL:   url,
		ObjectKey:   key,
		ContentType: storage.ImageContentType,
		ExpiresIn:   int(storage.URLExpiry.Seconds()),
	}

	return respond(http.StatusOK, answer)
}
