//go:build e2e

// End-to-end tests for the deployed product API.
// They create real test products and upload a test file to S3.
// Set API_URL to the API's base URL, then run from 06's golang/ directory:
//
//	go test -tags e2e ./...
//
// Without the e2e tag, Go excludes this file.
package e2e

import (
	"06-online_store_product_catalog_api/internal/models"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

// httpClient limits each request, including reading the response body.
var httpClient = &http.Client{
	Timeout: 15 * time.Second,
}

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// baseURL reads the deployed API's address from API_URL.
// GitHub Actions sets it; manual runs need it set in the terminal.
// If it is missing, the current test fails and stops.
func baseURL(t *testing.T) string {
	// Show a failure at the line that called this helper.
	t.Helper()

	apiURL := os.Getenv("API_URL")

	if apiURL == "" {
		t.Fatal("API_URL is not set")
	}

	return apiURL
}

// ---------------------------------------------------------------------

// sendAPIRequest marks product API requests as end-to-end test traffic.
func sendAPIRequest(method, url string, body io.Reader) (*http.Response, error) {
	// Step 1: build the request without sending it. A nil body means there is no body.
	req, err := http.NewRequest(method, url, body)

	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	// Step 2: mark the request as coming from the end-to-end tests.
	req.Header.Set("X-Traffic-Source", "e2e")

	// Step 3: set the JSON content type for POST and PUT requests.
	if method == http.MethodPost || method == http.MethodPut {
		req.Header.Set("Content-Type", "application/json")
	}

	// Step 4: send the request and return the response and any error.
	return httpClient.Do(req)
}

// ---------------------------------------------------------------------

// getWithRetry retries a GET when the request fails or returns status 500 or above.
// It is used for the first API check after deployment.
// Other responses are returned so the test can check their status and body.
func getWithRetry(t *testing.T, url string) *http.Response {
	t.Helper()

	// Step 1: set the retry limit and the delay between attempts.
	const attempts = 6
	const delay = 5 * time.Second

	var lastErr error

	// Step 2: try the GET, waiting only between attempts.
	for i := 0; i < attempts; i++ {
		if i > 0 {
			time.Sleep(delay)
		}

		resp, err := sendAPIRequest(http.MethodGet, url, nil)

		// Step 3: retry request errors and server errors.
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 500 {
			// Close the body because this response will not be used.
			resp.Body.Close()
			lastErr = fmt.Errorf("status %d", resp.StatusCode)
			continue
		}

		// Step 4: return other responses for the test to check.
		return resp
	}

	// Step 5: all attempts failed; stop the test and show the last error.
	t.Fatalf("GET %s never succeeded after %d attempts: %v", url, attempts, lastErr)

	// Go requires a return here, although t.Fatalf stops the test.
	return nil
}

// ---------------------------------------------------------------------

// waitForImageKey waits until the API returns a product with a saved photo key.
// The upload can finish before the S3 trigger saves these details.
// It keeps checking until a key appears or the attempt limit is reached.
func waitForImageKey(t *testing.T, apiURL, productID string) models.Product {
	t.Helper()

	// Step 1: set the check limit and the delay between requests.
	const attempts = 15
	const delay = time.Second

	// Step 2: read the product repeatedly, waiting only between requests.
	for i := 0; i < attempts; i++ {
		if i > 0 {
			time.Sleep(delay)
		}

		resp, err := sendAPIRequest(http.MethodGet, apiURL+"/products/"+productID, nil)

		// Step 3: try again if the request failed or the API did not return 200.
		if err != nil {
			continue
		}

		if resp.StatusCode != http.StatusOK {
			// Close the body because this response will not be read.
			resp.Body.Close()
			continue
		}

		// Step 4: read the product and return it once a photo key is present.
		// decodeProduct also closes the response body.
		product := decodeProduct(t, resp)

		if product.ImageKey != "" {
			return product
		}
	}

	// Step 5: stop the test if no photo key was returned within the attempt limit.
	t.Fatalf("product %s has no image_key after %d tries: the S3 trigger never saved the photo", productID, attempts)

	return models.Product{}
}

// ---------------------------------------------------------------------

// putJSON sends a PUT request with a JSON body and returns the HTTP response.
// The caller must close the response body when finished.
func putJSON(t *testing.T, url string, body []byte) *http.Response {
	t.Helper()

	resp, err := sendAPIRequest(http.MethodPut, url, bytes.NewReader(body))

	if err != nil {
		t.Fatalf("PUT %s: %v", url, err)
	}

	return resp
}

// ---------------------------------------------------------------------

// putBytes sends raw file bytes using PUT, with the supplied Content-Type.
// The caller must close the returned response body.
func putBytes(t *testing.T, url, contentType string, body []byte) *http.Response {
	t.Helper()

	// Step 1: build the PUT request using the raw file bytes.
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))

	if err != nil {
		t.Fatalf("build PUT request: %v", err)
	}

	// Step 2: use the Content-Type supplied by the test.
	req.Header.Set("Content-Type", contentType)

	// Step 3: send the request and stop the test if sending fails.
	resp, err := httpClient.Do(req)

	if err != nil {
		t.Fatalf("PUT photo: %v", err)
	}

	// Step 4: return the response so the test can check the upload status.
	return resp
}

// ---------------------------------------------------------------------

// decodeProduct reads one product from a JSON response and closes the body.
// If decoding fails, it stops the current test.
func decodeProduct(t *testing.T, resp *http.Response) models.Product {
	t.Helper()

	// Step 1: close the body when this helper finishes, even if decoding fails.
	defer resp.Body.Close()

	// Step 2: decode the JSON into a Product.
	var product models.Product

	err := json.NewDecoder(resp.Body).Decode(&product)

	if err != nil {
		t.Fatalf("decode product: %v", err)
	}

	return product
}

// ---------------------------------------------------------------------

// decodeProducts reads a product list from a JSON response and closes the body.
// If decoding fails, it stops the current test.
func decodeProducts(t *testing.T, resp *http.Response) []models.Product {
	t.Helper()

	// Step 1: close the body when this helper finishes, even if decoding fails.
	defer resp.Body.Close()

	// Step 2: decode the JSON array into a product slice.
	var products []models.Product

	err := json.NewDecoder(resp.Body).Decode(&products)

	if err != nil {
		t.Fatalf("decode products: %v", err)
	}

	return products
}

// ---------------------------------------------------------------------

// createProduct sends POST /products with the supplied title and fixed test values.
// It returns the product from the API response, including its generated ID.
func createProduct(t *testing.T, apiURL, title string) models.Product {
	t.Helper()

	// Step 1: build the product input and encode it as JSON.
	body, err := json.Marshal(models.ProductInput{
		Title:       title,
		Category:    "Electronics",
		Description: "Created by the end-to-end tests",
		Price:       9.99,
	})

	if err != nil {
		t.Fatalf("build create body: %v", err)
	}

	// Step 2: send the JSON to create the product.
	resp, err := sendAPIRequest(http.MethodPost, apiURL+"/products", bytes.NewReader(body))

	if err != nil {
		t.Fatalf("POST /products: %v", err)
	}

	// Step 3: require 201 Created before reading the product.
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /products: status = %d, want 201", resp.StatusCode)
	}

	// Step 4: read the created product; decodeProduct also closes the body.
	product := decodeProduct(t, resp)

	// Step 5: require an ID so later requests can use this product.
	if product.ID == "" {
		t.Fatal("POST /products: no id in the response")
	}

	return product
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// TestProductAPI checks the deployed product API and its CORS preflight response.
// It covers reads, creation, updates, a missing product and an outdated version.
// Later checks reuse the created product, so failed prerequisites stop the test.
func TestProductAPI(t *testing.T) {
	apiURL := baseURL(t)

	// Step 1: check that the product list returns 200.
	// getWithRetry retries request failures and server errors after deployment.
	resp := getWithRetry(t, apiURL+"/products")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products: status = %d, want 200", resp.StatusCode)
	}

	// Step 2: check that the seeded product prod_001 returns 200.
	// GitHub Actions runs the seed script before these tests.
	resp, err := sendAPIRequest(http.MethodGet, apiURL+"/products/prod_001", nil)

	if err != nil {
		t.Fatalf("GET /products/prod_001: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products/prod_001: status = %d, want 200", resp.StatusCode)
	}

	// Step 3: check that a missing product returns 404 Not Found, not 500.
	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products/prod_999", nil)

	if err != nil {
		t.Fatalf("GET /products/prod_999: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /products/prod_999: status = %d, want 404", resp.StatusCode)
	}

	// Step 4: check that category filtering returns only Electronics products.
	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products?category=Electronics", nil)

	if err != nil {
		t.Fatalf("GET /products?category=Electronics: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products?category=Electronics: status = %d, want 200", resp.StatusCode)
	}

	products := decodeProducts(t, resp)

	// The seed data contains Electronics products, so an empty list is a failure.
	if len(products) == 0 {
		t.Fatal("GET /products?category=Electronics: empty list, want seeded Electronics products")
	}

	for _, product := range products {
		if product.Category != "Electronics" {
			t.Errorf("got category %q, want Electronics", product.Category)
		}
	}

	// Step 5: create a product; the helper checks 201 and its generated ID.
	created := createProduct(t, apiURL, "E2E Test Product")

	// Step 6: read the product back using the ID returned by POST.
	// Require 200 and the expected title to check the saved product is readable.
	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products/"+created.ID, nil)

	if err != nil {
		t.Fatalf("GET /products/%s: %v", created.ID, err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products/%s: status = %d, want 200", created.ID, resp.StatusCode)
	}

	saved := decodeProduct(t, resp)

	if saved.Title != "E2E Test Product" {
		t.Errorf("Title = %q, want %q", saved.Title, "E2E Test Product")
	}

	// Step 7: change the title using version 1 and require version 2 in the reply.
	updatedTitle := "Updated E2E Test Product"

	updateBody, err := json.Marshal(models.ProductInput{
		Title:       updatedTitle,
		Category:    "Electronics",
		Description: "Created by the end-to-end tests",
		Price:       9.99,
		Version:     1,
	})

	if err != nil {
		t.Fatalf("build update body: %v", err)
	}

	resp = putJSON(t, apiURL+"/products/"+created.ID, updateBody)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /products/%s: status = %d, want 200", created.ID, resp.StatusCode)
	}

	updated := decodeProduct(t, resp)

	if updated.Title != updatedTitle {
		t.Errorf("PUT Title = %q, want %q", updated.Title, updatedTitle)
	}

	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}

	// Step 8: read the product again and require the saved title and version.
	// This catches old cached data as well as an update that was not saved.
	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products/"+created.ID, nil)

	if err != nil {
		t.Fatalf("GET /products/%s after update: %v", created.ID, err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		t.Fatalf("GET /products/%s after update: status = %d, want 200", created.ID, resp.StatusCode)
	}

	savedAfterUpdate := decodeProduct(t, resp)

	if savedAfterUpdate.Title != updatedTitle {
		t.Errorf("GET after update Title = %q, want %q", savedAfterUpdate.Title, updatedTitle)
	}

	if savedAfterUpdate.Version != 2 {
		t.Errorf("GET after update Version = %d, want 2", savedAfterUpdate.Version)
	}

	// Step 9: repeat the same PUT with version 1 and require 409 Conflict.
	// The saved product is now at version 2, so this old request must be rejected.
	resp = putJSON(t, apiURL+"/products/"+created.ID, updateBody)

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("PUT /products/%s (stale): status = %d, want 409", created.ID, resp.StatusCode)
	}

	// Step 10: check that OPTIONS returns 200 and the expected CORS origin.
	// Browsers may send OPTIONS before a cross-origin API request.
	resp, err = sendAPIRequest(http.MethodOptions, apiURL+"/products", nil)

	if err != nil {
		t.Fatalf("OPTIONS /products: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("OPTIONS /products: status = %d, want 200", resp.StatusCode)
	}

	allowOrigin := resp.Header.Get("Access-Control-Allow-Origin")

	if allowOrigin != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, "*")
	}
}

// ---------------------------------------------------------------------

// TestProductPhotoFlow checks the upload, photo-event handler and download together.
// It uses a new product so the photo key starts empty.
// The downloaded bytes must match the uploaded bytes.
func TestProductPhotoFlow(t *testing.T) {
	apiURL := baseURL(t)

	// Small placeholder bytes test the upload, metadata and download.
	// This test does not check whether the file is a valid JPEG.
	photo := []byte("end-to-end photo upload test")

	// Step 1: create a new product with no photo key yet.
	product := createProduct(t, apiURL, "E2E Photo Product")

	// Step 2: ask the API for this product's S3 upload link and require 200.
	resp, err := sendAPIRequest(http.MethodPost, apiURL+"/products/"+product.ID+"/upload-url", nil)

	if err != nil {
		t.Fatalf("POST upload-url: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST upload-url: status = %d, want 200", resp.StatusCode)
	}

	// Read only upload_url; the other response fields are not needed here.
	var uploadLink struct {
		UploadURL string `json:"upload_url"`
	}

	err = json.NewDecoder(resp.Body).Decode(&uploadLink)

	if err != nil {
		t.Fatalf("decode upload-url answer: %v", err)
	}

	// Step 3: send the same bytes with the wrong Content-Type, text/plain.
	// The link was signed for image/jpeg; require 403 Forbidden.
	resp = putBytes(t, uploadLink.UploadURL, "text/plain", photo)

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("upload as text/plain: status = %d, want 403", resp.StatusCode)
	}

	// Step 4: upload directly to S3 with Content-Type image/jpeg and require 200.
	resp = putBytes(t, uploadLink.UploadURL, "image/jpeg", photo)

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload the photo: status = %d, want 200", resp.StatusCode)
	}

	// Step 5: wait until the API returns this product's photo key.
	// The S3 event handler saves these details after the upload.
	productWithPhoto := waitForImageKey(t, apiURL, product.ID)

	// Check that the saved key and byte count match the uploaded file.
	wantKey := "products/" + product.ID + "/main.jpg"

	if productWithPhoto.ImageKey != wantKey {
		t.Errorf("image_key = %q, want %q", productWithPhoto.ImageKey, wantKey)
	}

	if productWithPhoto.ImageSize != int64(len(photo)) {
		t.Errorf("image_size = %d, want %d (the bytes uploaded)", productWithPhoto.ImageSize, len(photo))
	}

	// Step 6: ask the API for this product's download link and require 200.
	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products/"+product.ID+"/image-url", nil)

	if err != nil {
		t.Fatalf("GET image-url: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET image-url: status = %d, want 200", resp.StatusCode)
	}

	// Read only download_url; the other response fields are not needed here.
	var downloadLink struct {
		DownloadURL string `json:"download_url"`
	}

	err = json.NewDecoder(resp.Body).Decode(&downloadLink)

	if err != nil {
		t.Fatalf("decode image-url answer: %v", err)
	}

	// Step 7: download the file directly from S3 using the signed link.
	// Require 200 and verify that the bytes match the upload exactly.
	resp, err = httpClient.Get(downloadLink.DownloadURL)

	if err != nil {
		t.Fatalf("download the photo: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download the photo: status = %d, want 200", resp.StatusCode)
	}

	downloadedBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		t.Fatalf("read the photo: %v", err)
	}

	if !bytes.Equal(downloadedBytes, photo) {
		t.Errorf("downloaded %d bytes that don't match the %d uploaded", len(downloadedBytes), len(photo))
	}

	// Step 8: request a download link for a new product without a photo.
	// Require 404 Not Found because the product has no saved photo key.
	productWithoutPhoto := createProduct(t, apiURL, "E2E Product Without Photo")

	resp, err = sendAPIRequest(http.MethodGet, apiURL+"/products/"+productWithoutPhoto.ID+"/image-url", nil)

	if err != nil {
		t.Fatalf("GET image-url without a photo: %v", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET image-url without a photo: status = %d, want 404", resp.StatusCode)
	}
}
