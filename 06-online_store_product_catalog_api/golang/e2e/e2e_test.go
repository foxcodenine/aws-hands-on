//go:build e2e

// Runs against the real, deployed API - never a fake, never local. go test
// ./... skips this file; only go test -tags e2e ./... runs it, and only with
// API_URL pointing at a real deployment. Can also be run by hand: export
// API_URL, then go test -tags e2e ./e2e/... from golang/.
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

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// baseURL reads the deployed API's URL from the environment. The workflow
// sets it from terraform output -raw api_url; running this by hand needs the
// same export first.
func baseURL(t *testing.T) string {
	t.Helper()

	url := os.Getenv("API_URL")

	if url == "" {
		t.Fatal("API_URL is not set")
	}

	return url
}

// ---------------------------------------------------------------------

// getWithRetry gives API Gateway a few seconds to settle right after a
// deploy - the same reason the old smoke test's curl used --retry. Only the
// very first request needs this; once it succeeds, the API is warmed up for
// every request after it.
func getWithRetry(t *testing.T, url string) *http.Response {
	t.Helper()

	const attempts = 6
	const delay = 5 * time.Second

	var lastErr error

	for i := 0; i < attempts; i++ {

		if i > 0 {
			time.Sleep(delay)
		}

		resp, err := http.Get(url)

		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode >= 500 {
			resp.Body.Close()
			lastErr = fmt.Errorf("status %d", resp.StatusCode)
			continue
		}

		return resp
	}

	t.Fatalf("GET %s never succeeded after %d attempts: %v", url, attempts, lastErr)

	return nil
}

// ---------------------------------------------------------------------

// waitForImageKey asks for a product once a second until its image_key
// appears. The S3 trigger saves it on its own, a moment after the upload, so
// the test can't know exactly when. Like getWithRetry, but it waits for a
// field to change rather than for the API to answer. Gives up after 15 tries.
func waitForImageKey(t *testing.T, url, id string) models.Product {
	t.Helper()

	const attempts = 15
	const delay = time.Second

	for i := 0; i < attempts; i++ {

		if i > 0 {
			time.Sleep(delay)
		}

		resp, err := http.Get(url + "/products/" + id)

		if err != nil {
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			continue
		}

		product := decodeProduct(t, resp)

		if product.ImageKey != "" {
			return product
		}
	}

	t.Fatalf("product %s has no image_key after %d tries: the S3 trigger never saved the photo", id, attempts)

	return models.Product{}
}

// ---------------------------------------------------------------------

// doPut sends a PUT with a JSON body - net/http has no http.Put, unlike
// http.Get and http.Post.
func doPut(t *testing.T, url string, body []byte) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))

	if err != nil {
		t.Fatalf("build PUT request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		t.Fatalf("PUT %s: %v", url, err)
	}

	return resp
}

// ---------------------------------------------------------------------

// decodeProduct reads a single Product from a response body and closes it.
func decodeProduct(t *testing.T, resp *http.Response) models.Product {
	t.Helper()

	defer resp.Body.Close()

	var product models.Product

	err := json.NewDecoder(resp.Body).Decode(&product)

	if err != nil {
		t.Fatalf("decode product: %v", err)
	}

	return product
}

// ---------------------------------------------------------------------

// decodeProducts reads a list of Products from a response body and closes it.
func decodeProducts(t *testing.T, resp *http.Response) []models.Product {
	t.Helper()

	defer resp.Body.Close()

	var products []models.Product

	err := json.NewDecoder(resp.Body).Decode(&products)

	if err != nil {
		t.Fatalf("decode products: %v", err)
	}

	return products
}

// ---------------------------------------------------------------------

// putBytes sends a PUT with a raw body and the given Content-Type - for the
// photo upload, where the body is the file itself, not JSON.
func putBytes(t *testing.T, url, contentType string, body []byte) *http.Response {
	t.Helper()

	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(body))

	if err != nil {
		t.Fatalf("build PUT request: %v", err)
	}

	req.Header.Set("Content-Type", contentType)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		t.Fatalf("PUT photo: %v", err)
	}

	return resp
}

// ---------------------------------------------------------------------

// createProduct makes a fresh product with a POST and returns it, as saved.
func createProduct(t *testing.T, url, title string) models.Product {
	t.Helper()

	body, err := json.Marshal(models.ProductInput{
		Title:       title,
		Category:    "Electronics",
		Description: "Created by the end-to-end tests",
		Price:       9.99,
	})

	if err != nil {
		t.Fatalf("build create body: %v", err)
	}

	resp, err := http.Post(url+"/products", "application/json", bytes.NewReader(body))

	if err != nil {
		t.Fatalf("POST /products: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /products: status = %d, want 201", resp.StatusCode)
	}

	return decodeProduct(t, resp)
}

// ---------------------------------------------------------------------
// Test
// ---------------------------------------------------------------------

// TestEndToEnd walks the same three checks the old bash smoke test did, then
// the happy path of every route, plus two error checks worth doing for real:
// a real 404, and a stale-version 409 against the actual table. Each step
// builds on the one before it (the id a POST returns is what the later
// requests use), so a failure calls t.Fatalf - there is no point running the
// rest once an earlier step didn't hold.
func TestEndToEnd(t *testing.T) {
	url := baseURL(t)

	// 1. The list answers 200. Retries cover the seconds API Gateway needs
	// right after a deploy.
	resp := getWithRetry(t, url+"/products")
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products: status = %d, want 200", resp.StatusCode)
	}

	// 2. A seeded product answers 200, so the Lambda can read the table.
	resp, err := http.Get(url + "/products/prod_001")

	if err != nil {
		t.Fatalf("GET /products/prod_001: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products/prod_001: status = %d, want 200", resp.StatusCode)
	}

	// 3. A missing product answers 404, not 500.
	resp, err = http.Get(url + "/products/prod_999")

	if err != nil {
		t.Fatalf("GET /products/prod_999: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("GET /products/prod_999: status = %d, want 404", resp.StatusCode)
	}

	// 4. Filtering by category only returns that category.
	resp, err = http.Get(url + "/products?category=Electronics")

	if err != nil {
		t.Fatalf("GET /products?category=Electronics: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /products?category=Electronics: status = %d, want 200", resp.StatusCode)
	}

	products := decodeProducts(t, resp)

	for _, p := range products {
		if p.Category != "Electronics" {
			t.Errorf("got category %q, want Electronics", p.Category)
		}
	}

	// 5. Creating a product answers 201, with a new id.
	newProduct, err := json.Marshal(models.ProductInput{
		Title:       "E2E Test Product",
		Category:    "Electronics",
		Description: "Created by the end-to-end tests",
		Price:       9.99,
	})

	if err != nil {
		t.Fatalf("build create body: %v", err)
	}

	resp, err = http.Post(url+"/products", "application/json", bytes.NewReader(newProduct))

	if err != nil {
		t.Fatalf("POST /products: %v", err)
	}

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /products: status = %d, want 201", resp.StatusCode)
	}

	created := decodeProduct(t, resp)

	if created.ID == "" {
		t.Fatal("POST /products: no id in the response")
	}

	// 6. The new product is really saved, not just echoed back.
	resp, err = http.Get(url + "/products/" + created.ID)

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

	// 7. Updating with the current version succeeds and bumps the version.
	update, err := json.Marshal(models.ProductInput{
		Title:       "E2E Test Product",
		Category:    "Electronics",
		Description: "Created by the end-to-end tests",
		Price:       9.99,
		Version:     1,
	})

	if err != nil {
		t.Fatalf("build update body: %v", err)
	}

	resp = doPut(t, url+"/products/"+created.ID, update)

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT /products/%s: status = %d, want 200", created.ID, resp.StatusCode)
	}

	updated := decodeProduct(t, resp)

	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}

	// 8. The same PUT again, still version 1, is now stale: 409.
	resp = doPut(t, url+"/products/"+created.ID, update)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("PUT /products/%s (stale): status = %d, want 409", created.ID, resp.StatusCode)
	}

	// 9. OPTIONS answers with the CORS headers.
	req, err := http.NewRequest(http.MethodOptions, url+"/products", nil)

	if err != nil {
		t.Fatalf("build OPTIONS request: %v", err)
	}

	resp, err = http.DefaultClient.Do(req)

	if err != nil {
		t.Fatalf("OPTIONS /products: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("OPTIONS /products: status = %d, want 200", resp.StatusCode)
	}

	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
	}
}

// ---------------------------------------------------------------------

// TestPhotoTrip follows one photo all the way: a link to upload it, the
// upload straight to S3, the S3 trigger saving it on the product, and a link
// to download it again. It uses a fresh product, so the seed step can't get
// in the way.
func TestPhotoTrip(t *testing.T) {
	url := baseURL(t)

	// The "photo". S3 never looks inside the file - it only checks the
	// Content-Type the link was signed for - so any bytes will do.
	photo := []byte("not really a jpeg - S3 only checks the Content-Type header")

	// 1. A fresh product to put the photo on.
	product := createProduct(t, url, "E2E Photo Product")

	// 2. Ask for its upload link.
	resp, err := http.Post(url+"/products/"+product.ID+"/upload-url", "application/json", nil)

	if err != nil {
		t.Fatalf("POST upload-url: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST upload-url: status = %d, want 200", resp.StatusCode)
	}

	var link struct {
		UploadURL string `json:"upload_url"`
	}

	err = json.NewDecoder(resp.Body).Decode(&link)

	if err != nil {
		t.Fatalf("decode upload-url answer: %v", err)
	}

	// 3. The same upload as text/plain is refused with 403: the link was signed
	// for image/jpeg only, so this proves keepContentType still works against
	// the real S3. A refused upload stores nothing.
	resp = putBytes(t, link.UploadURL, "text/plain", photo)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("upload as text/plain: status = %d, want 403", resp.StatusCode)
	}

	// 4. Upload the photo straight to S3, with the Content-Type the link was
	// signed for.
	resp = putBytes(t, link.UploadURL, "image/jpeg", photo)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload the photo: status = %d, want 200", resp.StatusCode)
	}

	// 5. Wait for the S3 trigger to save the photo on the product. The size
	// comes from S3's own event, so it must match the bytes just uploaded.
	withPhoto := waitForImageKey(t, url, product.ID)

	wantKey := "products/" + product.ID + "/main.jpg"

	if withPhoto.ImageKey != wantKey {
		t.Errorf("image_key = %q, want %q", withPhoto.ImageKey, wantKey)
	}

	if withPhoto.ImageSize != int64(len(photo)) {
		t.Errorf("image_size = %d, want %d (the bytes uploaded)", withPhoto.ImageSize, len(photo))
	}

	// 6. Ask for a download link.
	resp, err = http.Get(url + "/products/" + product.ID + "/image-url")

	if err != nil {
		t.Fatalf("GET image-url: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET image-url: status = %d, want 200", resp.StatusCode)
	}

	var download struct {
		DownloadURL string `json:"download_url"`
	}

	err = json.NewDecoder(resp.Body).Decode(&download)

	if err != nil {
		t.Fatalf("decode image-url answer: %v", err)
	}

	// 7. Download the photo with that link, straight from S3, and check it's
	// exactly the bytes uploaded in step 4 - the whole trip, start to end.
	resp, err = http.Get(download.DownloadURL)

	if err != nil {
		t.Fatalf("download the photo: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("download the photo: status = %d, want 200", resp.StatusCode)
	}

	got, err := io.ReadAll(resp.Body)

	if err != nil {
		t.Fatalf("read the photo: %v", err)
	}

	if !bytes.Equal(got, photo) {
		t.Errorf("downloaded %d bytes that don't match the %d uploaded", len(got), len(photo))
	}

	// 8. A product without a photo gets 404, not a link that fails later.
	noPhoto := createProduct(t, url, "E2E Product Without Photo")

	resp, err = http.Get(url + "/products/" + noPhoto.ID + "/image-url")

	if err != nil {
		t.Fatalf("GET image-url without a photo: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("GET image-url without a photo: status = %d, want 404", resp.StatusCode)
	}
}
