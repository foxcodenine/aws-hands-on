// Package api holds the Lambda handlers: the API Gateway routes, and the S3
// trigger that saves a product's photo.
package api

import (
	"06-online_store_product_catalog_api/internal/activity"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
	"06-online_store_product_catalog_api/internal/storage"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
)

// ProductStore lists the product operations used by the handlers.
// The DynamoDB, in-memory and cached repositories all have these methods.
// This lets handlers use any of them without changing their code.
type ProductStore interface {
	// GetProduct finds a product by ID. The bool reports whether it was found.
	GetProduct(ctx context.Context, productID string) (models.Product, bool, error)

	// GetAllProducts returns the product list.
	GetAllProducts(ctx context.Context) ([]models.Product, error)

	// GetProductsByCategory returns products in the given category.
	GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error)

	// InsertProduct adds a new product and rejects duplicate IDs.
	InsertProduct(ctx context.Context, product models.Product) error

	// UpdateProduct saves changes only if the version matches, and returns the updated product.
	UpdateProduct(ctx context.Context, product models.Product) (models.Product, error)

	// SetImage updates only the product's photo details.
	SetImage(ctx context.Context, productID, key string, size int64, uploadedAt string) error
}

// ---------------------------------------------------------------------

// ProductHandler handles product API requests and S3 photo-upload events.
// Lambda entrypoints in cmd/ create it at startup and select one method to run.
type ProductHandler struct {
	Repo           ProductStore    // reads and saves products through the chosen repository
	ActivitySender activity.Sender // sends product views when configured
}

// ---------------------------------------------------------------------

// NewProductHandler creates a handler using the supplied product repository.
// It only stores the repository; no product operations run here.
func NewProductHandler(repo ProductStore) ProductHandler {
	return ProductHandler{Repo: repo}
}

// ---------------------------------------------------------------------

// Get serves GET /products/{id}, returning one product as JSON.
func (h *ProductHandler) Get(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: read the product ID from the URL's {id} path parameter.
	productID := req.PathParameters["id"]

	if productID == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: look up the product and handle any repository error.
	product, found, err := h.Repo.GetProduct(ctx, productID)

	if err != nil {
		return fail(ctx, "get_product", productID, err)
	}

	// Step 3: the lookup worked but found no product (found is false), so return 404.
	if !found {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	// Step 4: build the response before recording a successful read.
	response, err := respond(http.StatusOK, product)

	if err != nil {
		return response, err
	}

	if h.ActivitySender != nil {
		h.sendProductView(ctx, productID, isTestTraffic(req))
	}

	return response, nil
}

// ---------------------------------------------------------------------

// sendProductView records a successful product read and logs a warning if the send fails.
func (h *ProductHandler) sendProductView(ctx context.Context, productID string, test bool) {
	view := activity.View{
		EventTime: time.Now().UTC(),
		EventType: "product_view",
		ProductID: productID,
		RequestID: lambdaRequestID(ctx),
		Test:      test,
	}

	// Use the shorter of 500 ms and the remaining request time.
	sendCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	err := h.ActivitySender.Send(sendCtx, view)

	if err != nil {
		slog.Warn("product view send failed", "op", "get_product", "id", productID, "request_id", view.RequestID, "err", err)
	}
}

// ---------------------------------------------------------------------

// isTestTraffic checks whether the request is marked as end-to-end test traffic.
func isTestTraffic(req events.APIGatewayProxyRequest) bool {
	// Step 1: look for X-Traffic-Source: e2e in single-value headers.
	// Ignore capitalisation in the header name.
	for name, value := range req.Headers {
		if strings.EqualFold(name, "X-Traffic-Source") && value == "e2e" {
			return true
		}
	}

	// Step 2: check multi-value headers for the same marker in any value.
	for name, values := range req.MultiValueHeaders {
		if strings.EqualFold(name, "X-Traffic-Source") && slices.Contains(values, "e2e") {
			return true
		}
	}

	// Step 3: treat requests without the marker as normal traffic.
	return false
}

// ---------------------------------------------------------------------

// Query serves GET /products and returns a product list as JSON.
// Adding ?category=Electronics requests only that category's products.
func (h *ProductHandler) Query(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: read the optional category. Missing or empty means no filter.
	category := req.QueryStringParameters["category"]

	// Step 2: read the product list, with or without a category filter.
	var products []models.Product
	var err error

	if category == "" {
		products, err = h.Repo.GetAllProducts(ctx)
	} else {
		products, err = h.Repo.GetProductsByCategory(ctx, category)
	}

	// Step 3: handle any repository error. A list request has no product ID.
	if err != nil {
		return fail(ctx, "query_products", "", err)
	}

	// Step 4: return 200 with the product list as JSON.
	return respond(http.StatusOK, products)
}

// ---------------------------------------------------------------------

// Insert serves POST /products, validates the input and creates a new product.
func (h *ProductHandler) Insert(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: decode JSON into a map to check which fields the client sent.
	var body map[string]any
	err := json.Unmarshal([]byte(req.Body), &body)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	// Step 2: reject a client-supplied ID; the server generates it.
	_, hasID := body["id"]

	if hasID {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product id is not allowed")
	}

	// Step 3: decode product fields into their Go types, then validate their values.
	// This catches wrong types too, such as "price": "cheap".
	var input models.ProductInput
	err = json.Unmarshal([]byte(req.Body), &input)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	problems := input.Validate()

	if len(problems) > 0 {
		return rejectValidation(ctx, problems)
	}

	// Step 4: build version 1 with a generated ID and server-set audit fields.
	// The audit fields record who created/updated the product and when.
	now := time.Now().UTC().Format(time.RFC3339)
	callerARN := callerIdentityARN(req)

	product := models.Product{
		ID:          uuid.NewString(),
		Title:       input.Title,
		Category:    input.Category,
		Description: input.Description,
		Price:       input.Price,
		Version:     1,
		CreatedAt:   now,
		CreatedBy:   callerARN,
		UpdatedAt:   now,
		UpdatedBy:   callerARN,
	}

	// Step 5: save the product and handle duplicate IDs or other repository errors.
	// An existing ID must not overwrite the saved product.
	err = h.Repo.InsertProduct(ctx, product)

	if errors.Is(err, repository.ErrProductExists) {
		return reject(ctx, http.StatusConflict, codeConflict, "Product already exists")
	}

	if err != nil {
		return fail(ctx, "insert_product", product.ID, err)
	}

	// Step 6: return 201 Created with the new product as JSON.
	return respond(http.StatusCreated, product)
}

// ---------------------------------------------------------------------

// Update serves PUT /products/{id} and updates an existing product.
func (h *ProductHandler) Update(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: read the product ID from the URL, not the request body.
	productID := req.PathParameters["id"]

	if productID == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: decode the JSON and validate product fields, as in Insert.
	var input models.ProductInput
	err := json.Unmarshal([]byte(req.Body), &input)

	if err != nil {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Invalid JSON")
	}

	problems := input.Validate()

	if len(problems) > 0 {
		return rejectValidation(ctx, problems)
	}

	// Step 3: require the version the client last read (1 or greater).
	// The repository checks that it still matches before saving.
	if input.Version < 1 {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "version is required: send the version you last read")
	}

	// Step 4: build the changes. The server sets UpdatedAt and UpdatedBy.
	product := models.Product{
		ID:          productID,
		Title:       input.Title,
		Category:    input.Category,
		Description: input.Description,
		Price:       input.Price,
		Version:     input.Version,
		UpdatedAt:   time.Now().UTC().Format(time.RFC3339),
		UpdatedBy:   callerIdentityARN(req),
	}

	// Step 5: save the changes. A missing product returns 404; an old version returns 409.
	updatedProduct, err := h.Repo.UpdateProduct(ctx, product)

	if errors.Is(err, repository.ErrProductNotFound) {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	if errors.Is(err, repository.ErrVersionConflict) {
		return reject(ctx, http.StatusConflict, codeConflict, "Product was modified by another user. Please refresh and try again.")
	}

	if err != nil {
		return fail(ctx, "update_product", productID, err)
	}

	// Step 6: return 200 with the saved product, including its increased version.
	return respond(http.StatusOK, updatedProduct)
}

// ---------------------------------------------------------------------

// ProcessImage handles S3 uploads, not API Gateway requests.
// It saves each product photo's key, size and upload time.
// Returning a save error lets Lambda retry the event.
func (h *ProductHandler) ProcessImage(ctx context.Context, event events.S3Event) error {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return success or an error for the event.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	for _, record := range event.Records {
		// Step 1: decode S3's object key; in the event, "+" represents a space.
		// If decoding fails, skip this record; retrying cannot fix its key.
		objectKey, err := url.QueryUnescape(record.S3.Object.Key)

		if err != nil {
			slog.Warn("skipping a key that can't be decoded", "key", record.S3.Object.Key, "err", err, "request_id", lambdaRequestID(ctx))
			continue
		}

		// Step 2: extract the product ID from products/{id}/main.jpg.
		// Skip unrelated keys because they are not product photos.
		productID, isProductPhoto := storage.ProductIDFromKey(objectKey)

		if !isProductPhoto {
			slog.Warn("skipping a key that isn't a product photo", "key", objectKey, "request_id", lambdaRequestID(ctx))
			continue
		}

		// Step 3: save the photo key, size and event time on the product.
		// The event provides these details, so no S3 lookup is needed.
		uploadedAt := record.EventTime.UTC().Format(time.RFC3339)

		err = h.Repo.SetImage(ctx, productID, objectKey, record.S3.Object.Size, uploadedAt)

		// Step 4: return save errors so Lambda can retry the whole event.
		// A retry can repeat earlier records; SetImage leaves product versions unchanged.
		// A missing product is an error too, rather than silently ignored.
		if err != nil {
			slog.Error("process_image failed", "op", "process_image", "id", productID, "key", objectKey, "err", err, "request_id", lambdaRequestID(ctx))

			return fmt.Errorf("save photo %s: %w", objectKey, err)
		}

		// Step 5: log that this photo's details were saved.
		slog.Info("photo saved", "id", productID, "key", objectKey, "size", record.S3.Object.Size, "request_id", lambdaRequestID(ctx))
	}

	return nil
}

// ---------------------------------------------------------------------

// callerIdentityARN reads the caller's AWS identity ARN from the API Gateway request.
// AWS user or role making the API request
// CreatedBy and UpdatedBy use this value to record who made a change.
// If no ARN was supplied, it returns "unknown".
func callerIdentityARN(req events.APIGatewayProxyRequest) string {
	identityARN := req.RequestContext.Identity.UserArn

	if identityARN == "" {
		return "unknown"
	}

	return identityARN
}
