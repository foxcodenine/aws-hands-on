//go:build unit

package api

import (
	"06-online_store_product_catalog_api/internal/activity"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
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

func (s brokenStore) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	return s.Err
}

// ---------------------------------------------------------------------

// timeoutHTTPClient records attempts and returns a fixed error without AWS access.
type timeoutHTTPClient struct {
	Calls int
	Err   error
}

func (c *timeoutHTTPClient) Do(request *http.Request) (*http.Response, error) {
	c.Calls++

	if c.Err != nil {
		return nil, c.Err
	}

	return nil, errors.New("unexpected HTTP attempt")
}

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
	err = json.Unmarshal([]byte(resp.Body), &product)

	if err != nil {
		t.Fatalf("body is not a product: %v", err)
	}

	if product.Title != "Wireless Headphones" {
		t.Errorf("Title = %q, want %q", product.Title, "Wireless Headphones")
	}
}

// ---------------------------------------------------------------------

type recordingActivitySender struct {
	Views    []activity.View
	Deadline time.Time
	Err      error
}

func (s *recordingActivitySender) Send(ctx context.Context, view activity.View) error {
	s.Views = append(s.Views, view)
	s.Deadline, _ = ctx.Deadline()
	return s.Err
}

// ---------------------------------------------------------------------

func TestGetRecordsProductView(t *testing.T) {
	cases := []struct {
		name         string
		headers      map[string]string
		multiHeaders map[string][]string
		wantTest     bool
	}{
		{name: "ordinary request"},
		{name: "test request", headers: map[string]string{"x-traffic-source": "e2e"}, wantTest: true},
		{name: "test request with multi-value headers", multiHeaders: map[string][]string{"X-Traffic-Source": {"e2e"}}, wantTest: true},
		{name: "other traffic source", headers: map[string]string{"X-Traffic-Source": "manual"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHandler()
			sender := &recordingActivitySender{}
			h.ActivitySender = sender
			ctx := lambdacontext.NewContext(context.Background(), &lambdacontext.LambdaContext{
				AwsRequestID: "view-request-123",
			})
			req := getEvent("prod_001")
			req.Headers = tc.headers
			req.MultiValueHeaders = tc.multiHeaders

			before := time.Now()
			resp, err := h.Get(ctx, req)
			after := time.Now()

			if err != nil || resp.StatusCode != http.StatusOK {
				t.Fatalf("Get returned status %d, error %v, want 200 with no error", resp.StatusCode, err)
			}

			if len(sender.Views) != 1 {
				t.Fatalf("sent %d views, want 1", len(sender.Views))
			}

			view := sender.Views[0]
			if view.EventType != "product_view" || view.ProductID != "prod_001" || view.RequestID != "view-request-123" || view.Test != tc.wantTest {
				t.Errorf("unexpected view: %+v, want product_view for prod_001 and view-request-123 with test=%t", view, tc.wantTest)
			}

			if view.EventTime.Before(before) || view.EventTime.After(after) {
				t.Errorf("event time %s falls outside the request", view.EventTime)
			}

			if sender.Deadline.Before(before.Add(500*time.Millisecond)) || sender.Deadline.After(after.Add(500*time.Millisecond)) {
				t.Errorf("send deadline %s, want 500 ms from the send", sender.Deadline)
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestGetDoesNotRecordAViewForFailedReads(t *testing.T) {
	cases := []struct {
		name       string
		productID  string
		repo       ProductStore
		wantStatus int
	}{
		{name: "missing ID", wantStatus: http.StatusBadRequest},
		{name: "missing product", productID: "prod_999", wantStatus: http.StatusNotFound},
		{name: "repository error", productID: "prod_001", repo: brokenStore{Err: errors.New("read failed")}, wantStatus: http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newHandler()
			if tc.repo != nil {
				h.Repo = tc.repo
			}

			sender := &recordingActivitySender{}
			h.ActivitySender = sender

			resp, err := h.Get(context.Background(), getEvent(tc.productID))

			if err != nil || resp.StatusCode != tc.wantStatus {
				t.Fatalf("Get returned status %d, error %v, want %d with no error", resp.StatusCode, err, tc.wantStatus)
			}

			if len(sender.Views) != 0 {
				t.Errorf("sent %d views, want none", len(sender.Views))
			}
		})
	}
}

// ---------------------------------------------------------------------

func TestGetReturnsProductWhenViewSendFails(t *testing.T) {
	h := newHandler()
	sender := &recordingActivitySender{Err: errors.New("send failed")}
	h.ActivitySender = sender

	// The handler reserves one second, leaving less than 500 ms for the send.
	lambdaDeadline := time.Now().Add(1250 * time.Millisecond)
	ctx, cancel := context.WithDeadline(context.Background(), lambdaDeadline)
	defer cancel()

	resp, err := h.Get(ctx, getEvent("prod_001"))

	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Get returned status %d, error %v, want 200 with no error", resp.StatusCode, err)
	}

	if len(sender.Views) != 1 {
		t.Fatalf("sent %d views, want 1", len(sender.Views))
	}

	if !sender.Deadline.Equal(lambdaDeadline.Add(-time.Second)) {
		t.Errorf("send deadline %s, want the earlier handler deadline", sender.Deadline)
	}

	var product models.Product
	err = json.Unmarshal([]byte(resp.Body), &product)

	if err != nil || product.ID != "prod_001" {
		t.Errorf("response body = %q, error %v, want product prod_001", resp.Body, err)
	}
}

// ---------------------------------------------------------------------

// Checks that GET with an id that doesn't exist returns 404.
func TestGetReturns404WhenProductMissing(t *testing.T) {
	h := newHandler()

	resp, err := h.Get(context.Background(), getEvent("prod_999"))

	if err != nil {
		t.Fatal(err)
	}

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
	resp, err := h.Get(ctx, getEvent("prod_999"))

	if err != nil {
		t.Fatal(err)
	}

	// Assert: the same id comes back in the error body.
	var parsed struct {
		Error struct {
			RequestID string `json:"request_id"`
		} `json:"error"`
	}

	err = json.Unmarshal([]byte(resp.Body), &parsed)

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

	resp, err := h.Get(context.Background(), events.APIGatewayProxyRequest{})

	if err != nil {
		t.Fatal(err)
	}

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
	err = json.Unmarshal([]byte(resp.Body), &product)

	if err != nil {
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

// POST rejects client-supplied IDs because the server generates them.
func TestInsertReturns400WithClientSuppliedID(t *testing.T) {
	// Arrange
	h := newHandler()
	body := `{"id":"custom-id","title":"Gaming Mouse","category":"Electronics","description":"RGB gaming mouse","price":49.99}`

	// Act
	resp, err := h.Insert(context.Background(), postEvent(body))

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 400 {
		t.Fatalf("StatusCode = %d, want 400", resp.StatusCode)
	}

	want := `{"error":{"code":"bad_request","message":"Product id is not allowed"}}`

	if resp.Body != want {
		t.Errorf("Body = %s, want %s", resp.Body, want)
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

	resp, err := h.Insert(context.Background(), postEvent(body))

	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}

	products, err := repo.GetAllProducts(context.Background())

	if err != nil {
		t.Fatal(err)
	}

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

	resp, err := h.Insert(context.Background(), postEvent(body))

	if err != nil {
		t.Fatal(err)
	}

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

	err = json.Unmarshal([]byte(resp.Body), &parsed)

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

	resp, err := h.Insert(context.Background(), postEvent(body))

	if err != nil {
		t.Fatal(err)
	}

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
	err = json.Unmarshal([]byte(resp.Body), &product)

	if err != nil {
		t.Fatalf("body is not a product: %v", err)
	}

	if product.Version != 2 {
		t.Errorf("Version = %d, want 2", product.Version)
	}
}

// ---------------------------------------------------------------------

// Invalid PUT fields must not change the saved product.
func TestUpdateReturns400OnInvalidInputAndProductUnchanged(t *testing.T) {
	// Arrange
	h := newHandler()
	ctx := context.Background()
	before, found, err := h.Repo.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatal(err)
	}

	if !found {
		t.Fatal("prod_001 is missing from the test catalog")
	}

	body := `{"title":"Changed title","category":"Electronics","description":"Changed description","price":-10,"version":1}`

	// Act
	resp, err := h.Update(ctx, putEvent("prod_001", body))

	// Assert
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}

	after, found, err := h.Repo.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatal(err)
	}

	if !found {
		t.Fatal("prod_001 disappeared after the invalid update")
	}

	if after != before {
		t.Errorf("product changed after invalid update: got %+v, want %+v", after, before)
	}
}

// ---------------------------------------------------------------------

// Checks that PUT on an id that doesn't exist returns 404: PUT never creates
// a product.
func TestUpdateReturns404WhenProductMissing(t *testing.T) {
	h := newHandler()

	body := `{"title":"Wireless Headphones","category":"Electronics","description":"Over-ear headphones with active noise cancellation","price":179.99,"version":1}`

	resp, err := h.Update(context.Background(), putEvent("prod_999", body))

	if err != nil {
		t.Fatal(err)
	}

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

	firstUpdate, err := h.Update(context.Background(), putEvent("prod_001", body))

	if err != nil {
		t.Fatal(err)
	}

	if firstUpdate.StatusCode != 200 {
		t.Fatalf("first update StatusCode = %d, want 200", firstUpdate.StatusCode)
	}

	resp, err := h.Update(context.Background(), putEvent("prod_001", body))

	if err != nil {
		t.Fatal(err)
	}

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

	resp, err := h.Update(context.Background(), putEvent("prod_001", body))

	if err != nil {
		t.Fatal(err)
	}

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
	err = json.Unmarshal([]byte(resp.Body), &products)

	if err != nil {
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

	resp, err := h.Query(context.Background(), queryEvent("Electronics"))

	if err != nil {
		t.Fatal(err)
	}

	var products []models.Product
	err = json.Unmarshal([]byte(resp.Body), &products)

	if err != nil {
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

	resp, err := h.Query(context.Background(), queryEvent("Toys"))

	if err != nil {
		t.Fatal(err)
	}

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

	getOK, getOKErr := h.Get(context.Background(), getEvent("prod_001"))
	insertOK, insertOKErr := h.Insert(context.Background(), postEvent(insertBody))
	getMissingID, getMissingIDErr := h.Get(context.Background(), events.APIGatewayProxyRequest{})
	getMissingProduct, getMissingProductErr := h.Get(context.Background(), getEvent("prod_999"))

	// The first update succeeds and moves the version on, so the same version
	// again is now stale.
	firstUpdate, err := h.Update(context.Background(), putEvent("prod_001", updateBody))

	if err != nil {
		t.Fatal(err)
	}

	if firstUpdate.StatusCode != 200 {
		t.Fatalf("first update StatusCode = %d, want 200", firstUpdate.StatusCode)
	}

	updateStale, updateStaleErr := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name   string
		status int
		resp   events.APIGatewayProxyResponse
		err    error
	}{
		{"200 Get", 200, getOK, getOKErr},
		{"201 Insert", 201, insertOK, insertOKErr},
		{"400 Get without id", 400, getMissingID, getMissingIDErr},
		{"404 Get missing product", 404, getMissingProduct, getMissingProductErr},
		{"409 Update stale version", 409, updateStale, updateStaleErr},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err != nil {
				t.Fatal(c.err)
			}

			if c.resp.StatusCode != c.status {
				t.Fatalf("StatusCode = %d, want %d", c.resp.StatusCode, c.status)
			}

			allowOrigin := c.resp.Headers["Access-Control-Allow-Origin"]

			if allowOrigin != "*" {
				t.Errorf("Access-Control-Allow-Origin = %q, want %q", allowOrigin, "*")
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

	getResp, getErr := h.Get(context.Background(), getEvent("prod_001"))
	queryResp, queryErr := h.Query(context.Background(), queryEvent(""))
	insertResp, insertErr := h.Insert(context.Background(), postEvent(insertBody))
	updateResp, updateErr := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name string
		resp events.APIGatewayProxyResponse
		err  error
	}{
		{"Get", getResp, getErr},
		{"Query", queryResp, queryErr},
		{"Insert", insertResp, insertErr},
		{"Update", updateResp, updateErr},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err != nil {
				t.Fatal(c.err)
			}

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

	getResp, getErr := h.Get(context.Background(), getEvent("prod_001"))
	queryResp, queryErr := h.Query(context.Background(), queryEvent(""))
	insertResp, insertErr := h.Insert(context.Background(), postEvent(insertBody))
	updateResp, updateErr := h.Update(context.Background(), putEvent("prod_001", updateBody))

	cases := []struct {
		name string
		resp events.APIGatewayProxyResponse
		err  error
	}{
		{"Get", getResp, getErr},
		{"Query", queryResp, queryErr},
		{"Insert", insertResp, insertErr},
		{"Update", updateResp, updateErr},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err != nil {
				t.Fatal(c.err)
			}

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

func TestGetReturns503ForTimeouts(t *testing.T) {
	cases := []struct {
		name             string
		requestExpired   bool
		httpError        error
		wantHTTPAttempts int
	}{
		{name: "request deadline", requestExpired: true, wantHTTPAttempts: 0},
		{name: "HTTP attempt timeout", httpError: os.ErrDeadlineExceeded, wantHTTPAttempts: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange: use the real repository and SDK with a fixed HTTP error.
			transport := &timeoutHTTPClient{Err: tc.httpError}
			client := dynamodb.New(dynamodb.Options{
				Region:           "eu-west-1",
				Credentials:      aws.AnonymousCredentials{},
				HTTPClient:       transport,
				RetryMaxAttempts: 1,
			})
			repo := repository.NewProductRepository(client, "test-products")
			h := NewProductHandler(repo)
			deadline := time.Now().Add(10 * time.Second)

			if tc.requestExpired {
				// Less than a second remains, so requestContext expires immediately.
				deadline = time.Now().Add(500 * time.Millisecond)
			}

			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()
			ctx = lambdacontext.NewContext(ctx, &lambdacontext.LambdaContext{
				AwsRequestID: "timeout-test",
			})

			// Act
			response, err := h.Get(ctx, getEvent("prod_001"))

			// Assert: the client gets a usable error response with its request ID.
			if err != nil {
				t.Fatalf("handler failed: %v", err)
			}

			if response.StatusCode != http.StatusServiceUnavailable {
				t.Fatalf("status = %d, want 503", response.StatusCode)
			}

			want := `{"error":{"code":"service_unavailable","message":"Service temporarily unavailable. Please try again later.","request_id":"timeout-test"}}`

			if response.Body != want {
				t.Errorf("body = %s, want %s", response.Body, want)
			}

			if transport.Calls != tc.wantHTTPAttempts {
				t.Errorf("HTTP attempts = %d, want %d", transport.Calls, tc.wantHTTPAttempts)
			}
		})
	}
}

// ---------------------------------------------------------------------

// Checks that every kind of error answers in the same shape - code, message,
// request id - so a client parses one shape, not five. Each body is printed
// with t.Log, so `go test -tags unit -v -run TestErrorsShareOneShape ./internal/api/`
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
	badJSON, badJSONErr := h.Insert(ctx, postEvent(`{not json`))
	invalid, invalidErr := h.Insert(ctx, postEvent(`{"title":"","category":"InvalidCategory","price":-10}`))
	notFound, notFoundErr := h.Get(ctx, getEvent("prod_999"))

	// The first PUT moves prod_001 to version 2, so the second one is stale.
	firstUpdate, err := h.Update(ctx, putEvent("prod_001", updateBody))

	if err != nil {
		t.Fatal(err)
	}

	if firstUpdate.StatusCode != 200 {
		t.Fatalf("first update StatusCode = %d, want 200", firstUpdate.StatusCode)
	}

	conflict, conflictErr := h.Update(ctx, putEvent("prod_001", updateBody))

	internal, internalErr := broken.Get(ctx, getEvent("prod_001"))

	busy := NewProductHandler(brokenStore{Err: repository.ErrUnavailable})
	unavailable, unavailableErr := busy.Get(ctx, getEvent("prod_001"))

	cases := []struct {
		name     string
		resp     events.APIGatewayProxyResponse
		status   int
		wantCode string
		err      error
	}{
		{"400 bad request", badJSON, 400, codeBadRequest, badJSONErr},
		{"400 validation", invalid, 400, codeValidationError, invalidErr},
		{"404 not found", notFound, 404, codeNotFound, notFoundErr},
		{"409 conflict", conflict, 409, codeConflict, conflictErr},
		{"500 internal", internal, 500, codeInternalError, internalErr},
		{"503 unavailable", unavailable, 503, codeServiceUnavailable, unavailableErr},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err != nil {
				t.Fatal(c.err)
			}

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

// s3Event builds the event S3 sends when one object lands: its key, its size,
// and when it happened. The S3 version of getEvent.
func s3Event(key string, size int64) events.S3Event {
	return events.S3Event{
		Records: []events.S3EventRecord{
			{
				EventTime: time.Date(2026, 10, 6, 10, 0, 0, 0, time.UTC),
				S3: events.S3Entity{
					Object: events.S3Object{Key: key, Size: size},
				},
			},
		},
	}
}

// ---------------------------------------------------------------------

// A photo for a real product is saved on it - key, size and time from the
// event - and the version doesn't move.
func TestProcessImageSavesThePhoto(t *testing.T) {
	// Arrange
	h := newHandler()
	ctx := context.Background()

	// Act
	err := h.ProcessImage(ctx, s3Event("products/prod_001/main.jpg", 2048))

	// Assert
	if err != nil {
		t.Fatalf("ProcessImage: %v", err)
	}

	got, found, err := h.Repo.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatal(err)
	}

	if !found {
		t.Fatal("prod_001 is missing after saving its photo")
	}

	if got.ImageKey != "products/prod_001/main.jpg" {
		t.Errorf("ImageKey = %q, want products/prod_001/main.jpg", got.ImageKey)
	}

	if got.ImageSize != 2048 {
		t.Errorf("ImageSize = %d, want 2048", got.ImageSize)
	}

	if got.ImageUploadedAt != "2026-10-06T10:00:00Z" {
		t.Errorf("ImageUploadedAt = %q, want the event's time, 2026-10-06T10:00:00Z", got.ImageUploadedAt)
	}

	if got.Version != 1 {
		t.Errorf("Version = %d, want 1 (a photo doesn't change the version)", got.Version)
	}
}

// ---------------------------------------------------------------------

// A key that isn't a product photo is skipped: no error (a retry wouldn't
// help), and nothing is saved.
func TestProcessImageSkipsOtherKeys(t *testing.T) {
	h := newHandler()
	ctx := context.Background()

	err := h.ProcessImage(ctx, s3Event("other/file.txt", 100))

	if err != nil {
		t.Errorf("err = %v, want nil - a key that isn't a photo is skipped", err)
	}

	products, err := h.Repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatal(err)
	}

	for _, p := range products {
		if p.ImageKey != "" {
			t.Errorf("%s has ImageKey %q, want nothing saved", p.ID, p.ImageKey)
		}
	}
}

// ---------------------------------------------------------------------

// A photo for a product that doesn't exist is an error, so Lambda retries and
// the failure shows up.
func TestProcessImageMissingProductIsAnError(t *testing.T) {
	h := newHandler()

	err := h.ProcessImage(context.Background(), s3Event("products/prod_999/main.jpg", 2048))

	if !errors.Is(err, repository.ErrProductNotFound) {
		t.Errorf("err = %v, want ErrProductNotFound", err)
	}
}

// ---------------------------------------------------------------------

// When saving fails (DynamoDB down), the error goes back to Lambda, so it
// tries the event again.
func TestProcessImageReturnsTheSaveError(t *testing.T) {
	h := NewProductHandler(brokenStore{Err: errors.New("dynamodb is down")})

	err := h.ProcessImage(context.Background(), s3Event("products/prod_001/main.jpg", 2048))

	if err == nil {
		t.Error("err = nil, want the save error, so Lambda retries")
	}
}
