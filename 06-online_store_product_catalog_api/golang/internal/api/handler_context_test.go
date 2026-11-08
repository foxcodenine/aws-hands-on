//go:build unit

package api

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"06-online_store_product_catalog_api/internal/models"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambdacontext"
)

// contextStore returns fixed data and remembers the contexts received from handlers.
type contextStore struct {
	Product  models.Product
	Contexts []context.Context
}

func (s *contextStore) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	s.Contexts = append(s.Contexts, ctx)

	return s.Product, true, nil
}

// ---------------------------------------------------------------------

func (s *contextStore) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	s.Contexts = append(s.Contexts, ctx)

	return []models.Product{s.Product}, nil
}

// ---------------------------------------------------------------------

func (s *contextStore) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	s.Contexts = append(s.Contexts, ctx)

	return []models.Product{s.Product}, nil
}

// ---------------------------------------------------------------------

func (s *contextStore) InsertProduct(ctx context.Context, product models.Product) error {
	s.Contexts = append(s.Contexts, ctx)

	return nil
}

// ---------------------------------------------------------------------

func (s *contextStore) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	s.Contexts = append(s.Contexts, ctx)

	return product, nil
}

// ---------------------------------------------------------------------

func (s *contextStore) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	s.Contexts = append(s.Contexts, ctx)

	return nil
}

// ---------------------------------------------------------------------

// contextSigner remembers the context used to prepare each photo link.
type contextSigner struct {
	Contexts []context.Context
}

func (s *contextSigner) UploadURL(ctx context.Context, objectKey string) (string, error) {
	s.Contexts = append(s.Contexts, ctx)

	return "https://example.com/upload", nil
}

// ---------------------------------------------------------------------

func (s *contextSigner) DownloadURL(ctx context.Context, objectKey string) (string, error) {
	s.Contexts = append(s.Contexts, ctx)

	return "https://example.com/download", nil
}

// ---------------------------------------------------------------------

func TestHandlersPassRequestContext(t *testing.T) {
	cases := []struct {
		name            string
		wantStatus      int
		wantStoreCalls  int
		wantSignerCalls int
	}{
		{name: "get", wantStatus: http.StatusOK, wantStoreCalls: 1},
		{name: "query all", wantStatus: http.StatusOK, wantStoreCalls: 1},
		{name: "query category", wantStatus: http.StatusOK, wantStoreCalls: 1},
		{name: "insert", wantStatus: http.StatusCreated, wantStoreCalls: 1},
		{name: "update", wantStatus: http.StatusOK, wantStoreCalls: 1},
		{name: "process image", wantStoreCalls: 2},
		{name: "upload URL", wantStatus: http.StatusOK, wantStoreCalls: 1, wantSignerCalls: 1},
		{name: "download URL", wantStatus: http.StatusOK, wantStoreCalls: 1, wantSignerCalls: 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Arrange: plain structs remember each call's context, without AWS access.
			repo := &contextStore{
				Product: models.Product{ID: "prod_001", ImageKey: "products/prod_001/main.jpg"},
			}
			signer := &contextSigner{}
			products := NewProductHandler(repo)
			images := NewImageHandler(repo, signer)
			lambdaDeadline := time.Now().Add(10 * time.Second)
			parent, cancelParent := context.WithDeadline(context.Background(), lambdaDeadline)
			defer cancelParent()
			parent = lambdacontext.NewContext(parent, &lambdacontext.LambdaContext{
				AwsRequestID: "handler-deadline-test",
			})
			var response events.APIGatewayProxyResponse
			var err error

			// Act: call the real handler, which should prepare the earlier deadline.
			switch tc.name {
			case "get":
				response, err = products.Get(parent, getEvent("prod_001"))
			case "query all":
				response, err = products.Query(parent, queryEvent(""))
			case "query category":
				response, err = products.Query(parent, queryEvent("Electronics"))
			case "insert":
				response, err = products.Insert(parent, postEvent(`{"title":"New product","category":"Electronics","description":"A new product","price":10}`))
			case "update":
				response, err = products.Update(parent, putEvent("prod_001", `{"title":"Updated product","category":"Electronics","description":"An updated product","price":10,"version":1}`))
			case "process image":
				event := s3Event("products/prod_001/main.jpg", 100)
				event.Records = append(event.Records, event.Records[0])
				err = products.ProcessImage(parent, event)
			case "upload URL":
				response, err = images.UploadURL(parent, uploadURLEvent("prod_001"))
			case "download URL":
				response, err = images.DownloadURL(parent, imageURLEvent("prod_001"))
			}

			// Assert: all calls share one deadline and the handler releases its timer.
			if err != nil {
				t.Fatalf("handler failed: %v", err)
			}

			if response.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.wantStatus)
			}

			if len(repo.Contexts) != tc.wantStoreCalls || len(signer.Contexts) != tc.wantSignerCalls {
				t.Fatalf("store calls = %d, signer calls = %d, want %d and %d", len(repo.Contexts), len(signer.Contexts), tc.wantStoreCalls, tc.wantSignerCalls)
			}

			contexts := append(repo.Contexts, signer.Contexts...)

			for _, ctx := range contexts {
				deadline, hasDeadline := ctx.Deadline()

				if !hasDeadline || !deadline.Equal(lambdaDeadline.Add(-time.Second)) {
					t.Errorf("call deadline = %v, want %v", deadline, lambdaDeadline.Add(-time.Second))
				}

				if ctx != contexts[0] {
					t.Error("all calls in one invocation should share the same context")
				}

				if lambdaRequestID(ctx) != "handler-deadline-test" {
					t.Error("the call's context should preserve Lambda's request ID")
				}

				if !errors.Is(ctx.Err(), context.Canceled) {
					t.Errorf("context after handler return = %v, want canceled", ctx.Err())
				}
			}

			if parent.Err() != nil {
				t.Errorf("handler should not cancel Lambda's context: %v", parent.Err())
			}
		})
	}
}
