package api

import (
	"06-online_store_product_catalog_api/internal/storage"
	"context"
	"net/http"

	"github.com/aws/aws-lambda-go/events"
)

// ImageSigner is what the photo routes need to make signed links. The real one
// is *storage.Presigner, which already has both methods; the tests use a plain
// struct that returns a fixed link or an error.
type ImageSigner interface {
	UploadURL(ctx context.Context, key string) (string, error)
	DownloadURL(ctx context.Context, key string) (string, error)
}

// ---------------------------------------------------------------------

// ImageHandler serves the photo routes. It needs the products, to check one
// exists, and a signer for the links - both are required, so a photo route
// can't be built without a signer.
type ImageHandler struct {
	Repo   ProductStore
	Signer ImageSigner
}

// ---------------------------------------------------------------------

func NewImageHandler(repo ProductStore, signer ImageSigner) ImageHandler {
	return ImageHandler{Repo: repo, Signer: signer}
}

// ---------------------------------------------------------------------

// uploadURLAnswer is the JSON that UploadURL sends back when it works (200).
// The json tags give each field its name in the JSON.
type uploadURLAnswer struct {
	UploadURL   string `json:"upload_url"`
	ObjectKey   string `json:"object_key"`
	ContentType string `json:"content_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// ---------------------------------------------------------------------

// UploadURL serves POST /products/{id}/upload-url. It returns a link that
// lets the client upload the product's photo straight to S3. Lambda only
// makes the link; the photo itself never goes through Lambda.
func (h *ImageHandler) UploadURL(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {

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
