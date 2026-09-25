package api

import (
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/repository"
	"context"
	"encoding/json"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

// The in-memory catalog is the test data: prod_001 exists, prod_999 doesn't.
func newHandler() ProductHandler {
	return NewProductHandler(repository.NewMemoryProductRepository())
}

// ---------------------------------------------------------------------

func TestGetReturns200WithTheProduct(t *testing.T) {
	h := newHandler()

	resp, err := h.Get(context.Background(), events.APIGatewayProxyRequest{
		PathParameters: map[string]string{"id": "prod_001"},
	})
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

func TestGetReturns404WhenProductMissing(t *testing.T) {
	h := newHandler()

	resp, _ := h.Get(context.Background(), events.APIGatewayProxyRequest{
		PathParameters: map[string]string{"id": "prod_999"},
	})

	if resp.StatusCode != 404 {
		t.Errorf("StatusCode = %d, want 404", resp.StatusCode)
	}
}

// ---------------------------------------------------------------------

// PathParameters["id"] has to match the {id} placeholder in api_gateway.tf. If
// those ever drift apart, every request looks like this one.
func TestGetReturns400WithoutID(t *testing.T) {
	h := newHandler()

	resp, _ := h.Get(context.Background(), events.APIGatewayProxyRequest{})

	if resp.StatusCode != 400 {
		t.Errorf("StatusCode = %d, want 400", resp.StatusCode)
	}
}
