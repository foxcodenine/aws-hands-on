package api

import (
	"06-online_store_product_catalog_api/internal/storage"
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// ImageSigner lists the methods used to create temporary S3 photo links.
// Lambda uses *storage.Presigner; tests use a fake that returns a fixed URL or error.
type ImageSigner interface {
	// UploadURL creates an upload link for the given S3 object key.
	UploadURL(ctx context.Context, objectKey string) (string, error)

	// DownloadURL creates a download link for the given S3 object key.
	DownloadURL(ctx context.Context, objectKey string) (string, error)
}

// ---------------------------------------------------------------------

// ImageHandler handles the product photo upload-link and download-link routes.
type ImageHandler struct {
	Repo   ProductStore // finds products and their saved photo details
	Signer ImageSigner  // creates temporary S3 upload and download links
}

// ---------------------------------------------------------------------

// NewImageHandler creates a handler using the supplied product repository and signer.
// It only stores them; no product lookups or link signing happen here.
func NewImageHandler(repo ProductStore, signer ImageSigner) ImageHandler {
	return ImageHandler{Repo: repo, Signer: signer}
}

// ---------------------------------------------------------------------

// uploadURLResponse is the successful JSON response from UploadURL.
// The client uses these fields to upload the photo directly to S3.
type uploadURLResponse struct {
	UploadURL   string `json:"upload_url"`   // temporary S3 upload link
	ObjectKey   string `json:"object_key"`   // photo's S3 key: products/{id}/main.jpg
	ContentType string `json:"content_type"` // Content-Type required for the upload
	ExpiresIn   int    `json:"expires_in"`   // link lifetime in seconds
}

// ---------------------------------------------------------------------

// UploadURL serves POST /products/{id}/upload-url. It returns a link that
// lets the client upload the product's photo straight to S3. Lambda only
// makes the link; the photo itself never goes through Lambda.
func (h *ImageHandler) UploadURL(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: read the product ID from the URL.
	productID := req.PathParameters["id"]

	if productID == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: check that the product exists before creating an upload link.
	// Signing a link does not check whether the product exists.
	_, found, err := h.Repo.GetProduct(ctx, productID)

	if err != nil {
		return fail(ctx, "upload_url", productID, err)
	}

	if !found {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	// Step 3: build the photo's S3 object key and create its upload link.
	objectKey := storage.ImageKey(productID)
	uploadURL, err := h.Signer.UploadURL(ctx, objectKey)

	if err != nil {
		return fail(ctx, "upload_url", productID, err)
	}

	// Step 4: build the upload details, including the required Content-Type
	// and the link's lifetime in seconds.
	responseBody := uploadURLResponse{
		UploadURL:   uploadURL,
		ObjectKey:   objectKey,
		ContentType: storage.ImageContentType,
		ExpiresIn:   int(storage.URLLifetime.Seconds()),
	}

	// Step 5: return 200 with the upload details as JSON.
	return respond(http.StatusOK, responseBody)
}

// ---------------------------------------------------------------------

// downloadURLResponse is the successful JSON response from DownloadURL.
type downloadURLResponse struct {
	DownloadURL string `json:"download_url"` // temporary S3 download link
	ExpiresIn   int    `json:"expires_in"`   // link lifetime in seconds
}

// ---------------------------------------------------------------------

// DownloadURL serves GET /products/{id}/image-url.
// It returns a temporary link to the product's photo in the private S3 bucket.
// The client downloads the photo directly from S3, not through Lambda.
func (h *ImageHandler) DownloadURL(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

	// requestContext returns a context that expires one second before Lambda times out.
	// This leaves time to return the response.
	ctx, cancel := requestContext(ctx)
	defer cancel()

	// Step 1: read the product ID from the URL.
	productID := req.PathParameters["id"]

	if productID == "" {
		return reject(ctx, http.StatusBadRequest, codeBadRequest, "Product ID required")
	}

	// Step 2: find the product and its saved photo details.
	product, found, err := h.Repo.GetProduct(ctx, productID)

	if err != nil {
		return fail(ctx, "image_url", productID, err)
	}

	if !found {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product not found")
	}

	// Step 3: stop if the product has no saved photo key.
	// A signed link alone does not prove a photo exists.
	if product.ImageKey == "" {
		return reject(ctx, http.StatusNotFound, codeNotFound, "Product has no image")
	}

	// Step 4: create a download link using the photo key saved by the S3 trigger.
	downloadURL, err := h.Signer.DownloadURL(ctx, product.ImageKey)

	if err != nil {
		return fail(ctx, "image_url", productID, err)
	}

	// Step 5: return 200 with the link and its lifetime in seconds as JSON.
	responseBody := downloadURLResponse{
		DownloadURL: downloadURL,
		ExpiresIn:   int(storage.URLLifetime.Seconds()),
	}

	return respond(http.StatusOK, responseBody)
}
