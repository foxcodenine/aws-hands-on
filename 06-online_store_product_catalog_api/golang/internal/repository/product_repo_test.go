//go:build unit

package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// Checks that isThrottled says yes to DynamoDB's three "busy" codes and no to
// everything else. No DynamoDB needed: a GenericAPIError is a fake AWS error
// with whatever code we give it. The SDK wraps its errors, so each one is
// wrapped here too, the way it arrives in the repository.
func TestIsThrottled(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"provisioned throughput", &smithy.GenericAPIError{Code: "ProvisionedThroughputExceededException"}, true},
		{"the SDK's own typed error", &types.ProvisionedThroughputExceededException{}, true},
		{"throttling", &smithy.GenericAPIError{Code: "ThrottlingException"}, true},
		{"request limit", &smithy.GenericAPIError{Code: "RequestLimitExceeded"}, true},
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

			got := isThrottled(err)

			if got != c.want {
				t.Errorf("isThrottled = %v, want %v", got, c.want)
			}
		})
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
