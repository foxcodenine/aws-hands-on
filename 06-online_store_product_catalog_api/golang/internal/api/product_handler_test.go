//go:build !integration

package api

import (
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// The in-memory catalog is the test data: prod_001 exists, prod_999 doesn't.
func newHandler() ProductHandler {
	return NewProductHandler(repository.NewMemoryProductRepository())
}

// ---------------------------------------------------------------------

// getEvent builds a GET /products/{id} request.
func getEvent(id string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		HTTPMethod:     http.MethodGet,
		PathParameters: map[string]string{"id": id},
	}
}

// ---------------------------------------------------------------------

// postEvent builds a POST /products request with the given body.
func postEvent(body string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodPost,
		Body:       body,
	}
}

// ---------------------------------------------------------------------

// putEvent builds a PUT /products/{id} request with the given body.
func putEvent(id, body string) events.APIGatewayProxyRequest {
	return events.APIGatewayProxyRequest{
		HTTPMethod:     http.MethodPut,
		PathParameters: map[string]string{"id": id},
		Body:           body,
	}
}

// ---------------------------------------------------------------------

// queryEvent builds a GET /products request, filtered by category when one is given.
func queryEvent(category string) events.APIGatewayProxyRequest {
	req := events.APIGatewayProxyRequest{
		HTTPMethod: http.MethodGet,
	}

	if category != "" {
		req.QueryStringParameters = map[string]string{"category": category}
	}

	return req
}

// ---------------------------------------------------------------------

// brokenStore implements ProductStore, but every method returns Err: a stand-in
// for a repository call that fails, e.g. DynamoDB is down.
type brokenStore struct {
	Err error
}

func (s brokenStore) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	return models.Product{}, false, s.Err
}

func (s brokenStore) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return nil, s.Err
}

func (s brokenStore) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	return nil, s.Err
}

func (s brokenStore) InsertProduct(ctx context.Context, product models.Product) error {
	return s.Err
}

func (s brokenStore) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	return models.Product{}, s.Err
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
// Tests
// ---------------------------------------------------------------------

// Checks that GET with an id that exists returns 200 and that product.
func TestGetReturns200WithTheProduct(t *testing.T) {
	h := newHandler()

	resp, err := h.Get(context.Background(), getEvent("prod_001"))
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var product models.Product
	if err := json.Unmarshal([]byte(resp.Body), &product); err != nil {
		t.Fatalf("body is not a product: %v", err)
	}
	if product.Title != "Wireless Headphones" {
		t.Errorf("Title = %q, want %q", product.Title, "Wireless Headphones")
	}
}

// ---------------------------------------------------------------------

// Checks that GET with an id that doesn't exist returns 404.
func TestGetReturns404WhenProductMissing(t *testing.T) {
	h := newHandler()

	resp, _ := h.Get(context.Background(), getEvent("prod_999"))

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that an error answer carries Lambda's request id, so a customer can
// quote it and I can find that call in CloudWatch.
func TestGetErrorIncludesRequestID(t *testing.T) {
	// Arrange: a context holding a request id, the way the Lambda runtime
	// hands one to the handler. context.Background() alone has none.
	h := newHandler()
	ctx := lambdacontext.NewContext(context.Background(), &lambdacontext.LambdaContext{
		AwsRequestID: "test-request-123",
	})

	// Act: a missing product, so the answer is an error.
	resp, _ := h.Get(ctx, getEvent("prod_999"))

	// Assert: the same id comes back in the error body.
	var parsed struct {
		Error struct {
			RequestID string `json:"request_id"`
		} `json:"error"`
	}

	err := json.Unmarshal([]byte(resp.Body), &parsed)

	if err != nil {
		t.Fatalf("body is not the error shape: %v", err)
	}

	if parsed.Error.RequestID != "test-request-123" {
		t.Errorf("request_id = %q, want %q", parsed.Error.RequestID, "test-request-123")
	}
}

// ---------------------------------------------------------------------

// Checks that GET with no id in the path returns 400. This is also what a
// misconfigured route looks like, since PathParameters["id"] would be missing
// the same way.
func TestGetReturns400WithoutID(t *testing.T) {
	h := newHandler()

	resp, _ := h.Get(context.Background(), events.APIGatewayProxyRequest{})

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that POST with a valid product returns 201, with a generated id and
// version 1.
func TestInsertReturns201WithNewIDAndVersion1(t *testing.T) {
	h := newHandler()

	body := `{"title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`

	resp, err := h.Insert(context.Background(), postEvent(body))
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 201 {
		t.Errorf("StatusCode = %d, want 201", resp.StatusCode)
	}

	var product models.Product
	if err := json.Unmarshal([]byte(resp.Body), &product); err != nil {
		t.Fatalf("body is not a product: %v", err)
	}

	if product.ID == "" {
		t.Error("ID is empty, want a generated id")
	}
	if product.Version != 1 {
		t.Errorf("Version = %d, want 1", product.Version)
	}
}

// ---------------------------------------------------------------------

// Checks that POST with invalid input (the course's bad example: empty title,
// unknown category, negative price, no description) returns 400 and writes
// nothing to the catalog - the Go version of assert_not_called.
func TestInsertReturns400OnInvalidInputAndCatalogUnchanged(t *testing.T) {
	repo := repository.NewMemoryProductRepository()
	h := NewProductHandler(repo)

	body := `{"title":"","category":"InvalidCategory","price":-10}`

	resp, _ := h.Insert(context.Background(), postEvent(body))

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}

	products, _ := repo.GetAllProducts(context.Background())
	if len(products) != 3 {
		t.Errorf("got %d products, want 3: the catalog must be unchanged", len(products))
	}
}

// ---------------------------------------------------------------------

// Checks that POST's validation failure answers 400, code validation_error,
// and one details entry per broken field - not one message squashed together.
func TestInsertReturns400WithValidationDetails(t *testing.T) {
	h := newHandler()

	body := `{"title":"","category":"InvalidCategory","price":-10}`

	resp, _ := h.Insert(context.Background(), postEvent(body))

	if resp.StatusCode != 400 {
		t.Fatalf("StatusCode = %d, want 400", resp.StatusCode)
	}

	var parsed struct {
		Error struct {
			Code    string   `json:"code"`
			Message string   `json:"message"`
			Details []string `json:"details"`
		} `json:"error"`
	}

	err := json.Unmarshal([]byte(resp.Body), &parsed)

	if err != nil {
		t.Fatalf("body is not the error shape: %v", err)
	}

	if parsed.Error.Code != "validation_error" {
		t.Errorf("Code = %q, want %q", parsed.Error.Code, "validation_error")
	}
	if len(parsed.Error.Details) != 4 {
		t.Errorf("got %d details, want 4: %v", len(parsed.Error.Details), parsed.Error.Details)
	}
}

// ---------------------------------------------------------------------

// Checks that POST returns 409 when the repository says the id already
// exists. Ids are server-generated, so this is a real collision only if two
// Lambdas somehow generate the same UUID - rare, but the handler still has to
// answer it correctly.
func TestInsertReturns409WhenIDAlreadyExists(t *testing.T) {
	h := NewProductHandler(brokenStore{Err: repository.ErrProductExists})

	body := `{"title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`

	resp, _ := h.Insert(context.Background(), postEvent(body))

	if resp.StatusCode != 409 {
		t.Errorf("StatusCode = %d, want 409", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that PUT with the current version updates the product and returns
// 200, with the version bumped by one.
func TestUpdateReturns200WithVersionBumped(t *testing.T) {
	h := newHandler()

	body := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	resp, err := h.Update(context.Background(), putEvent("prod_001", body))
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var product models.Product
	if err := json.Unmarshal([]byte(resp.Body), &product); err != nil {
		t.Fatalf("body is not a product: %v", err)
	}
	if product.Version != 2 {
		t.Errorf("Version = %d, want 2", product.Version)
	}
}

// ---------------------------------------------------------------------

// Checks that PUT on an id that doesn't exist returns 404: PUT never creates
// a product.
func TestUpdateReturns404WhenProductMissing(t *testing.T) {
	h := newHandler()

	body := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	resp, _ := h.Update(context.Background(), putEvent("prod_999", body))

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a second PUT with the same, now-stale version returns 409: the
// first PUT already moved the version on, so the second is out of date.
func TestUpdateReturns409OnStaleVersion(t *testing.T) {
	h := newHandler()

	body := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	_, err := h.Update(context.Background(), putEvent("prod_001", body))
	if err != nil {
		t.Fatal(err)
	}

	resp, _ := h.Update(context.Background(), putEvent("prod_001", body))

	if resp.StatusCode != 409 {
		t.Errorf("StatusCode = %d, want 409", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that PUT without a version returns 400: the client must send the
// version it last read.
func TestUpdateReturns400WithoutVersion(t *testing.T) {
	h := newHandler()

	body := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99}`

	resp, _ := h.Update(context.Background(), putEvent("prod_001", body))

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that GET /products with no category returns every product.
func TestQueryReturnsAllProducts(t *testing.T) {
	h := newHandler()

	resp, err := h.Query(context.Background(), queryEvent(""))
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("StatusCode = %d, want 200", resp.StatusCode)
	}

	var products []models.Product
	if err := json.Unmarshal([]byte(resp.Body), &products); err != nil {
		t.Fatalf("body is not a product list: %v", err)
	}
	if len(products) != 3 {
		t.Errorf("got %d products, want 3", len(products))
	}
}

// ---------------------------------------------------------------------

// Checks that GET /products?category= only returns products in that category.
func TestQueryFiltersByCategory(t *testing.T) {
	h := newHandler()

	resp, _ := h.Query(context.Background(), queryEvent("Electronics"))

	var products []models.Product
	if err := json.Unmarshal([]byte(resp.Body), &products); err != nil {
		t.Fatalf("body is not a product list: %v", err)
	}

	if len(products) != 2 {
		t.Errorf("got %d products, want 2", len(products))
	}
	for _, p := range products {
		if p.Category != "Electronics" {
			t.Errorf("got category %q, want Electronics", p.Category)
		}
	}
}

// ---------------------------------------------------------------------

// Checks that an unknown category answers [], not null: the client should
// never have to handle a missing body as "no results."
func TestQueryReturnsEmptyArrayForUnknownCategory(t *testing.T) {
	h := newHandler()

	resp, _ := h.Query(context.Background(), queryEvent("Toys"))

	if resp.Body != "[]" {
		t.Errorf("Body = %q, want []", resp.Body)
	}
}

// ---------------------------------------------------------------------

// Checks that the CORS header is on every response, not just the successful
// ones. reject() and fail() both call respond() under the hood, but nothing
// proved that end to end before this test. A header missing on an error
// response would let a browser block its own JavaScript from reading it.
func TestCORSHeaderOnEveryStatus(t *testing.T) {
	h := newHandler()

	insertBody := `{"title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`
	updateBody := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	getOK, _ := h.Get(context.Background(), getEvent("prod_001"))
	insertOK, _ := h.Insert(context.Background(), postEvent(insertBody))
	getMissingID, _ := h.Get(context.Background(), events.APIGatewayProxyRequest{})
	getMissingProduct, _ := h.Get(context.Background(), getEvent("prod_999"))

	// The first update succeeds and moves the version on, so the same version
	// again is now stale.
	h.Update(context.Background(), putEvent("prod_001", updateBody))
	updateStale, _ := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name   string
		status int
		resp   events.APIGatewayProxyResponse
	}{
		{"200 Get", 200, getOK},
		{"201 Insert", 201, insertOK},
		{"400 Get without id", 400, getMissingID},
		{"404 Get missing product", 404, getMissingProduct},
		{"409 Update stale version", 409, updateStale},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			if c.resp.StatusCode != c.status {
				t.Fatalf("StatusCode = %d, want %d", c.resp.StatusCode, c.status)
			}

			if got := c.resp.Headers["Access-Control-Allow-Origin"]; got != "*" {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, "*")
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that when the store itself fails, every handler answers 500 with the
// generic message - never the real error, which could leak internal details
// like a connection string or a table name.
func TestFailHidesTheRealErrorBehindA500(t *testing.T) {
	h := NewProductHandler(brokenStore{Err: errors.New("dial dynamodb: connection refused")})

	insertBody := `{"title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`
	updateBody := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	getResp, _ := h.Get(context.Background(), getEvent("prod_001"))
	queryResp, _ := h.Query(context.Background(), queryEvent(""))
	insertResp, _ := h.Insert(context.Background(), postEvent(insertBody))
	updateResp, _ := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name string
		resp events.APIGatewayProxyResponse
	}{
		{"Get", getResp},
		{"Query", queryResp},
		{"Insert", insertResp},
		{"Update", updateResp},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			if c.resp.StatusCode != 500 {
				t.Fatalf("StatusCode = %d, want 500", c.resp.StatusCode)
			}

			want := `{"error":{"code":"internal_error","message":"Internal server error"}}`
			if c.resp.Body != want {
				t.Errorf("Body = %s, want %s", c.resp.Body, want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that when DynamoDB is only busy, every handler answers 503 "try again
// later" instead of 500 - and still hides the real error. The store wraps
// ErrUnavailable around AWS's own text, the way the repository will, so this
// also checks errors.Is finds it inside.
func TestFailReturns503WhenUnavailable(t *testing.T) {
	awsErr := fmt.Errorf("%w: ThrottlingException: table products-dev", repository.ErrUnavailable)
	h := NewProductHandler(brokenStore{Err: awsErr})

	insertBody := `{"title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`
	updateBody := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	getResp, _ := h.Get(context.Background(), getEvent("prod_001"))
	queryResp, _ := h.Query(context.Background(), queryEvent(""))
	insertResp, _ := h.Insert(context.Background(), postEvent(insertBody))
	updateResp, _ := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name string
		resp events.APIGatewayProxyResponse
	}{
		{"Get", getResp},
		{"Query", queryResp},
		{"Insert", insertResp},
		{"Update", updateResp},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {

			if c.resp.StatusCode != 503 {
				t.Fatalf("StatusCode = %d, want 503", c.resp.StatusCode)
			}

			want := `{"error":{"code":"service_unavailable","message":"Service temporarily unavailable. Please try again later."}}`
			if c.resp.Body != want {
				t.Errorf("Body = %s, want %s", c.resp.Body, want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that every kind of error answers in the same shape - code, message,
// request id - so a client parses one shape, not five. Each body is printed
// with t.Log, so `go test -v -run TestErrorsShareOneShape ./internal/api/`
// shows them side by side to compare by eye.
func TestErrorsShareOneShape(t *testing.T) {
	ctx := lambdacontext.NewContext(context.Background(), &lambdacontext.LambdaContext{
		AwsRequestID: "test-request-123",
	})

	// What a real AWS error might say. It must stay in the logs and never
	// reach the customer.
	internalText := "ResourceNotFoundException: table products-dev not found"

	h := newHandler()
	broken := NewProductHandler(brokenStore{Err: errors.New(internalText)})

	updateBody := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	// Make every request first; the table below only reads the answers.
	badJSON, _ := h.Insert(ctx, postEvent(`{not json`))
	invalid, _ := h.Insert(ctx, postEvent(`{"title":"","category":"InvalidCategory","price":-10}`))
	notFound, _ := h.Get(ctx, getEvent("prod_999"))

	// The first PUT moves prod_001 to version 2, so the second one is stale.
	_, _ = h.Update(ctx, putEvent("prod_001", updateBody))
	conflict, _ := h.Update(ctx, putEvent("prod_001", updateBody))

	internal, _ := broken.Get(ctx, getEvent("prod_001"))

	busy := NewProductHandler(brokenStore{Err: repository.ErrUnavailable})
	unavailable, _ := busy.Get(ctx, getEvent("prod_001"))

	cases := []struct {
		name     string
		resp     events.APIGatewayProxyResponse
		status   int
		wantCode string
	}{
		{"400 bad request", badJSON, 400, codeBadRequest},
		{"400 validation", invalid, 400, codeValidationError},
		{"404 not found", notFound, 404, codeNotFound},
		{"409 conflict", conflict, 409, codeConflict},
		{"500 internal", internal, 500, codeInternalError},
		{"503 unavailable", unavailable, 503, codeServiceUnavailable},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Log(c.resp.Body)

			if c.resp.StatusCode != c.status {
				t.Errorf("StatusCode = %d, want %d", c.resp.StatusCode, c.status)
			}

			var parsed struct {
				Error struct {
					Code      string `json:"code"`
					Message   string `json:"message"`
					RequestID string `json:"request_id"`
				} `json:"error"`
			}

			err := json.Unmarshal([]byte(c.resp.Body), &parsed)

			if err != nil {
				t.Fatalf("body is not the error shape: %v", err)
			}

			if parsed.Error.Code != c.wantCode {
				t.Errorf("code = %q, want %q", parsed.Error.Code, c.wantCode)
			}

			if parsed.Error.Message == "" {
				t.Error("message is empty")
			}

			if parsed.Error.RequestID != "test-request-123" {
				t.Errorf("request_id = %q, want %q", parsed.Error.RequestID, "test-request-123")
			}

			if strings.Contains(c.resp.Body, "products-dev") {
				t.Errorf("body leaks internal details: %s", c.resp.Body)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that a real product gets 200 with the signed link, where the photo
// goes, the Content-Type to send, and how long the link lasts.
func TestUploadURLReturns200WithTheLink(t *testing.T) {
	// Arrange: the usual handler on the in-memory catalog, plus a signer that
	// always hands back the same made-up link.
	h := newHandler()
	h.Signer = fakeSigner{URL: "https://example.com/signed-link"}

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
	h := newHandler()
	h.Signer = fakeSigner{URL: "https://example.com/signed-link"}

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent("prod_999"))

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a request without an id in the path is refused.
func TestUploadURLReturns400WithoutID(t *testing.T) {
	h := newHandler()
	h.Signer = fakeSigner{URL: "https://example.com/signed-link"}

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent(""))

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// Checks that a failed signing answers 500, and the real error stays out of
// the response.
func TestUploadURLReturns500WhenSigningFails(t *testing.T) {
	h := newHandler()
	h.Signer = fakeSigner{Err: errors.New("no credentials for bucket products-secret")}

	resp, _ := h.UploadURL(context.Background(), uploadURLEvent("prod_001"))

	if resp.StatusCode != 500 {
		t.Fatalf("StatusCode = %d, want 500", resp.StatusCode)
	}

	if strings.Contains(resp.Body, "products-secret") {
		t.Errorf("body leaks the real error: %s", resp.Body)
	}
}
