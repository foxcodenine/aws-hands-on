//go:build unit

package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/smithy-go"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// failedLookupHTTPClient gives the SDK fixed error replies without contacting AWS.
// The update condition fails, then the lookup returns LookupErrorCode.
type failedLookupHTTPClient struct {
	LookupErrorCode string
}

func (c failedLookupHTTPClient) Do(request *http.Request) (*http.Response, error) {
	errorCode := "ConditionalCheckFailedException"

	if strings.HasSuffix(request.Header.Get("X-Amz-Target"), ".GetItem") {
		errorCode = c.LookupErrorCode
	}

	body := fmt.Sprintf(`{"__type":%q,"message":"test error"}`, errorCode)

	return &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": {"application/x-amz-json-1.0"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks temporary errors through wrappers like the ones the SDK returns.
func TestIsTemporary(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"provisioned throughput", &smithy.GenericAPIError{Code: "ProvisionedThroughputExceededException"}, true},
		{"the SDK's own typed error", &types.ProvisionedThroughputExceededException{}, true},
		{"throttling", &smithy.GenericAPIError{Code: "ThrottlingException"}, true},
		{"request limit", &smithy.GenericAPIError{Code: "RequestLimitExceeded"}, true},
		{"request deadline", context.DeadlineExceeded, true},
		{"SDK deadline wrapper", &smithy.CanceledError{Err: context.DeadlineExceeded}, true},
		{"HTTP timeout", &url.Error{Op: "Post", URL: "https://example.com", Err: os.ErrDeadlineExceeded}, true},
		{"AWS request timeout", &smithy.GenericAPIError{Code: "RequestTimeout"}, true},
		{"AWS request timeout exception", &smithy.GenericAPIError{Code: "RequestTimeoutException"}, true},
		{"canceled without a timeout", context.Canceled, false},
		{"HTTP failure without a timeout", &url.Error{Op: "Post", URL: "https://example.com", Err: errors.New("connection refused")}, false},
		{"other AWS error", &smithy.GenericAPIError{Code: "ResourceNotFoundException"}, false},
		{"not an AWS error", errors.New("boom"), false},
		{"no error", nil, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.err

			if err != nil {
				err = fmt.Errorf("operation error DynamoDB: GetItem: %w", err)
			}

			got := isTemporary(err)

			if got != c.want {
				t.Errorf("isTemporary = %v, want %v", got, c.want)
			}
		})
	}
}

// ---------------------------------------------------------------------

// errorHTTPClient returns an error or AWS error code without contacting AWS.
type errorHTTPClient struct {
	Err       error
	ErrorCode string
}

func (c errorHTTPClient) Do(request *http.Request) (*http.Response, error) {
	if c.Err != nil {
		return nil, c.Err
	}

	body := fmt.Sprintf(`{"__type":%q,"message":"test error"}`, c.ErrorCode)

	return &http.Response{
		StatusCode: http.StatusBadRequest,
		Header:     http.Header{"Content-Type": {"application/x-amz-json-1.0"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}, nil
}

// ---------------------------------------------------------------------

func TestProductRepositoryMapsTemporaryErrors(t *testing.T) {
	cases := []struct {
		name            string
		err             error
		code            string
		wantUnavailable bool
	}{
		{name: "request deadline", err: context.DeadlineExceeded, wantUnavailable: true},
		{name: "HTTP timeout", err: os.ErrDeadlineExceeded, wantUnavailable: true},
		{name: "throttling", code: "ProvisionedThroughputExceededException", wantUnavailable: true},
		{name: "AWS timeout", code: "RequestTimeout", wantUnavailable: true},
		{name: "other AWS error", code: "AccessDeniedException", wantUnavailable: false},
	}

	for _, operation := range []string{"get", "list", "category", "insert", "update", "set image"} {
		for _, tc := range cases {
			t.Run(operation+"/"+tc.name, func(t *testing.T) {
				// Arrange: one SDK attempt with a fixed HTTP result.
				client := dynamodb.New(dynamodb.Options{
					Region:           "eu-west-1",
					Credentials:      aws.AnonymousCredentials{},
					HTTPClient:       errorHTTPClient{Err: tc.err, ErrorCode: tc.code},
					RetryMaxAttempts: 1,
				})
				repo := NewProductRepository(client, "test-products")
				product := models.Product{ID: "prod_001", Version: 1}
				ctx := context.Background()
				var err error

				// Act
				switch operation {
				case "get":
					_, _, err = repo.GetProduct(ctx, product.ID)
				case "list":
					_, err = repo.GetAllProducts(ctx)
				case "category":
					_, err = repo.GetProductsByCategory(ctx, "Electronics")
				case "insert":
					err = repo.InsertProduct(ctx, product)
				case "update":
					_, err = repo.UpdateProduct(ctx, product)
				case "set image":
					err = repo.SetImage(ctx, product.ID, "products/prod_001/main.jpg", 100, "2026-11-08T12:00:00Z")
				}

				// Assert: unexpected AWS errors remain errors, without becoming 503s.
				if err == nil {
					t.Fatal("expected the SDK error to reach the caller")
				}

				if errors.Is(err, ErrUnavailable) != tc.wantUnavailable {
					t.Errorf("err = %v, want ErrUnavailable = %v", err, tc.wantUnavailable)
				}
			})
		}
	}
}

// ---------------------------------------------------------------------

// A throttled lookup must return ErrUnavailable, not ErrProductNotFound.
func TestUpdateProductReturnsTheLookupErrorWhenTheConditionFails(t *testing.T) {
	// Arrange: the SDK uses fixed replies, with retries disabled for this test.
	client := dynamodb.New(dynamodb.Options{
		Region:           "eu-west-1",
		Credentials:      aws.AnonymousCredentials{},
		HTTPClient:       failedLookupHTTPClient{LookupErrorCode: "ProvisionedThroughputExceededException"},
		RetryMaxAttempts: 1,
	})
	repo := NewProductRepository(client, "test-products")
	product := models.Product{ID: "prod_001", Version: 1}

	// Act
	_, err := repo.UpdateProduct(context.Background(), product)

	// Assert
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
}
