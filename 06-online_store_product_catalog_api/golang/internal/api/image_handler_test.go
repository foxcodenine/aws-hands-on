//go:build !integration

package api

import (
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newImageHandler is the photo routes' handler on the in-memory catalog
// (prod_001 exists, prod_999 doesn't), with the given signer.
func newImageHandler(signer ImageSigner) ImageHandler {
	return NewImageHandler(repository.NewMemoryProductRepository(), signer)
}

// ---------------------------------------------------------------------

// fakeSigner stands in for the real presigner: it returns URL, or Err when
// Err is set. A plain struct, like brokenStore - no AWS, no credentials.
type fakeSigner struct {
	URL string
	Err error
}

func (s fakeSigner) UploadURL(ctx context.Context, key string) (string, error) {
	return s.URL, s.Err
}

func (s fakeSigner) DownloadURL(ctx context.Context, key string) (string, error) {
	return s.URL, s.Err
}

// ---------------------------------------------------------------------

// uploadURLEvent builds a POST /products/{id}/upload-url request.
func uploadURLEvent(id string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		HTTPMethod:     http.MethodPost,
		PathParameters: map[string]string{"id": id},
	}
}

// ---------------------------------------------------------------------

// imageURLEvent builds a GET /products/{id}/image-url request.
func imageURLEvent(id string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		HTTPMethod:     http.MethodGet,
		PathParameters: map[string]string{"id": id},
	}
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that a real product gets 200 with the signed link, where the photo
// goes, the Content-Type to send, and how long the link lasts.
func TestUploadURLReturns200WithTheLink(t *testing.T) {
	// Arrange: the in-memory catalog, plus a signer that always hands back
	// the same made-up link.
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	// Act
	resp, _ := h.UploadURL(context.Background(), uploadURLEvent("prod_001"))

	// Assert
	if resp.StatusCode != 200 {
		t.Fatalf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var answer uploadURLAnswer

	err := json.Unmarshal([]byte(resp.Body), &answer)

	if err != nil {
		t.Fatalf("body is not the upload-url answer: %v", err)
	}

	if answer.UploadURL != "https://example.com/signed-link" {
		t.Errorf("upload_url = %q, want the signer's link", answer.UploadURL)
	}

	if answer.ObjectKey != "products/prod_001/main.jpg" {
		t.Errorf("object_key = %q, want products/prod_001/main.jpg", answer.ObjectKey)
	}

	if answer.ContentType != "image/jpeg" {
		t.Errorf("content_type = %q, want image/jpeg", answer.ContentType)
	}

	if answer.ExpiresIn != 3600 {
		t.Errorf("expires_in = %d, want 3600", answer.ExpiresIn)
	}
}

// ---------------------------------------------------------------------

// Checks that a product that doesn't exist gets no link.
func TestUploadURLReturns404WhenProductMissing(t *testing.T) {
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent("prod_999"))

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a request without an id in the path is refused.
func TestUploadURLReturns400WithoutID(t *testing.T) {
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent(""))

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a failed signing answers 500, and the real error stays out of
// the response.
func TestUploadURLReturns500WhenSigningFails(t *testing.T) {
	h := newImageHandler(fakeSigner{Err: errors.New("no credentials for bucket products-secret")})

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent("prod_001"))

	if resp.StatusCode != 500 {
		t.Fatalf("StatusCode = %d, want 500", resp.StatusCode)
	}

	if strings.Contains(resp.Body, "products-secret") {
		t.Errorf("body leaks the real error: %s", resp.Body)
	}
}

// ---------------------------------------------------------------------

// Checks that a product with a photo gets 200 with a signed link to it, and
// how long the link lasts.
func TestDownloadURLReturns200WithTheLink(t *testing.T) {
	// Arrange: prod_001 gets a photo first, the way the S3 trigger would save it.
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	err := h.Repo.SetImage(context.Background(), "prod_001", "products/prod_001/main.jpg", 48213, "2026-10-07T10:50:48Z")

	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	// Act
	resp, _ := h.DownloadURL(context.Background(), imageURLEvent("prod_001"))

	// Assert
	if resp.StatusCode != 200 {
		t.Fatalf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var answer downloadURLAnswer

	err = json.Unmarshal([]byte(resp.Body), &answer)

	if err != nil {
		t.Fatalf("body is not the image-url answer: %v", err)
	}

	if answer.DownloadURL != "https://example.com/signed-link" {
		t.Errorf("download_url = %q, want the signer's link", answer.DownloadURL)
	}

	if answer.ExpiresIn != 3600 {
		t.Errorf("expires_in = %d, want 3600", answer.ExpiresIn)
	}
}

// ---------------------------------------------------------------------

// Checks that a product that doesn't exist gets no link.
func TestDownloadURLReturns404WhenProductMissing(t *testing.T) {
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	resp, _ := h.DownloadURL(context.Background(), imageURLEvent("prod_999"))

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a real product without a photo gets 404 "no image" - not a link
// that would only fail later in the client.
func TestDownloadURLReturns404WhenProductHasNoImage(t *testing.T) {
	h := newImageHandler(fakeSigner{URL: "https://example.com/signed-link"})

	resp, _ := h.DownloadURL(context.Background(), imageURLEvent("prod_001"))

	if resp.StatusCode != 404 {
		t.Fatalf("StatusCode = %d, want 404", resp.StatusCode)
	}

	if !strings.Contains(resp.Body, "no image") {
		t.Errorf("body = %s, want the \"no image\" message", resp.Body)
	}
}

// ---------------------------------------------------------------------

// Checks that a failed signing answers 500, and the real error stays out of
// the response.
func TestDownloadURLReturns500WhenSigningFails(t *testing.T) {
	h := newImageHandler(fakeSigner{Err: errors.New("no credentials for bucket products-secret")})

	err := h.Repo.SetImage(context.Background(), "prod_001", "products/prod_001/main.jpg", 48213, "2026-10-07T10:50:48Z")

	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	resp, _ := h.DownloadURL(context.Background(), imageURLEvent("prod_001"))

	if resp.StatusCode != 500 {
		t.Fatalf("StatusCode = %d, want 500", resp.StatusCode)
	}

	if strings.Contains(resp.Body, "products-secret") {
		t.Errorf("body leaks the real error: %s", resp.Body)
	}
}
