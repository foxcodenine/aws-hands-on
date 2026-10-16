//go:build integration

// Runs the real ProductRepository against DynamoDB Local, not the in-memory
// catalog. go test ./... skips this file; only go test -tags integration ./...
// runs it, and only somewhere DynamoDB Local is actually running (the
// workflow's service container, or one started by hand).
package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newTestRepository connects to a DynamoDB Local that is already running
// (started elsewhere - the workflow's service container, or one started by
// hand) and gives the test its own table to work with. It does two things:
//
//  1. Builds a client pointed at DYNAMODB_ENDPOINT (default: the usual local
//     port), with placeholder credentials - DynamoDB Local doesn't check
//     them, but the SDK still needs something non-empty to build a client.
//  2. Creates a table shaped like dynamodb.tf, named uniquely for this test
//     so two tests never collide, and registers t.Cleanup to delete it once
//     the test ends, pass or fail.
//
// It returns the real ProductRepository, wired to that client and table,
// exactly as a Lambda would use it.
func newTestRepository(t *testing.T) (*ProductRepository, context.Context) {
	t.Helper()

	ctx := context.Background()

	endpoint := os.Getenv("DYNAMODB_ENDPOINT")

	if endpoint == "" {
		endpoint = "http://localhost:8000"
	}

	// DynamoDB Local doesn't check credentials, but the SDK still requires
	// something to be set, so these are placeholders, never real keys.
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("eu-west-1"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("local", "local", "")),
	)

	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})

	tableName := "integration-" + t.Name()

	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName:   aws.String(tableName),
		BillingMode: types.BillingModePayPerRequest,
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS},
			{AttributeName: aws.String("category"), AttributeType: types.ScalarAttributeTypeS},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName:  aws.String(categoryIndexName),
				Projection: &types.Projection{ProjectionType: types.ProjectionTypeAll},
				KeySchema: []types.KeySchemaElement{
					{AttributeName: aws.String("category"), KeyType: types.KeyTypeHash},
				},
			},
		},
	})

	if err != nil {
		t.Fatalf("create table: %v", err)
	}

	t.Cleanup(func() {
		_, err := client.DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String(tableName)})

		if err != nil {
			t.Logf("delete table: %v", err)
		}
	})

	return NewProductRepository(client, tableName), ctx
}

// ---------------------------------------------------------------------

// seedThreeProducts inserts the same three products the in-memory catalog
// starts with, so GetAllProducts and GetProductsByCategory have something
// realistic to read.
func seedThreeProducts(t *testing.T, ctx context.Context, repo *ProductRepository) {
	t.Helper()

	products := []models.Product{
		{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1},
		{ID: "prod_002", Title: "USB-C Cable", Category: "Electronics", Price: 12.99, Version: 1},
		{ID: "prod_003", Title: "Ceramic Mug", Category: "Home", Price: 8.49, Version: 1},
	}

	for _, p := range products {
		err := repo.InsertProduct(ctx, p)

		if err != nil {
			t.Fatalf("seed %s: %v", p.ID, err)
		}
	}
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that a product written with InsertProduct comes back from GetProduct.
func TestGetProductFindsAnExistingProduct(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, found, err := repo.GetProduct(ctx, "prod_001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !found {
		t.Fatal("found = false, want true")
	}
	if got.Title != "Wireless Headphones" {
		t.Errorf("Title = %q, want %q", got.Title, "Wireless Headphones")
	}
}

// ---------------------------------------------------------------------

// Checks that GetProduct on a missing id answers "not found", not an error.
func TestGetProductReturnsNotFoundForMissingID(t *testing.T) {
	repo, ctx := newTestRepository(t)

	_, found, err := repo.GetProduct(ctx, "prod_999")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if found {
		t.Error("found = true, want false")
	}
}

// ---------------------------------------------------------------------

// Checks that GetAllProducts, a Scan, returns every product in the table.
func TestGetAllProductsReturnsEveryProduct(t *testing.T) {
	repo, ctx := newTestRepository(t)

	seedThreeProducts(t, ctx, repo)

	products, err := repo.GetAllProducts(ctx)
	if err != nil {
		t.Fatalf("get all: %v", err)
	}

	if len(products) != 3 {
		t.Errorf("got %d products, want 3", len(products))
	}
}

// ---------------------------------------------------------------------

// Checks that GetProductsByCategory, a Query on category-index, only returns
// products in that category.
func TestGetProductsByCategoryFiltersOnTheIndex(t *testing.T) {
	repo, ctx := newTestRepository(t)

	seedThreeProducts(t, ctx, repo)

	products, err := repo.GetProductsByCategory(ctx, "Electronics")
	if err != nil {
		t.Fatalf("query: %v", err)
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

// Checks that an unknown category answers an empty slice, not nil.
func TestGetProductsByCategoryReturnsEmptySliceForUnknownCategory(t *testing.T) {
	repo, ctx := newTestRepository(t)

	seedThreeProducts(t, ctx, repo)

	products, err := repo.GetProductsByCategory(ctx, "Toys")
	if err != nil {
		t.Fatalf("query: %v", err)
	}

	if products == nil {
		t.Error("got nil, want an empty slice")
	}
	if len(products) != 0 {
		t.Errorf("got %d products, want 0", len(products))
	}
}

// ---------------------------------------------------------------------

// Checks that InsertProduct saves a product that GetProduct can then read back.
func TestInsertProductSavesAReadableProduct(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, found, err := repo.GetProduct(ctx, "prod_001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if !found {
		t.Fatal("found = false, want true")
	}
	if got.Price != 199.99 {
		t.Errorf("Price = %v, want 199.99", got.Price)
	}
}

// ---------------------------------------------------------------------

// Checks that inserting the same id twice is refused, proving
// attribute_not_exists(id) really works against a real DynamoDB.
func TestInsertProductRefusesADuplicateID(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("first insert: %v", err)
	}

	err = repo.InsertProduct(ctx, product)

	if !errors.Is(err, ErrProductExists) {
		t.Errorf("err = %v, want ErrProductExists", err)
	}
}

// ---------------------------------------------------------------------

// Checks that UpdateProduct with the current version saves the change and
// moves the version on by one.
func TestUpdateProductWithTheCurrentVersionSucceeds(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	product.Title = "Wireless Headphones v2"

	updated, err := repo.UpdateProduct(ctx, product)
	if err != nil {
		t.Fatalf("update: %v", err)
	}

	if updated.Title != "Wireless Headphones v2" {
		t.Errorf("Title = %q, want %q", updated.Title, "Wireless Headphones v2")
	}
	if updated.Version != 2 {
		t.Errorf("Version = %d, want 2", updated.Version)
	}
}

// ---------------------------------------------------------------------

// Checks that UpdateProduct with a stale version is refused, proving the
// version check in the condition expression really works.
func TestUpdateProductWithAStaleVersionIsRefused(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	_, err = repo.UpdateProduct(ctx, product)
	if err != nil {
		t.Fatalf("first update: %v", err)
	}

	// product.Version is still 1, but the stored product moved to version 2
	// on the first update above.
	_, err = repo.UpdateProduct(ctx, product)

	if !errors.Is(err, ErrVersionConflict) {
		t.Errorf("err = %v, want ErrVersionConflict", err)
	}
}

// ---------------------------------------------------------------------

// Checks that UpdateProduct on a missing id answers ErrProductNotFound, not
// ErrVersionConflict - the one extra lookup that tells them apart.
func TestUpdateProductOnAMissingIDReturnsNotFound(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_999", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	_, err := repo.UpdateProduct(ctx, product)

	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("err = %v, want ErrProductNotFound", err)
	}
}

// ---------------------------------------------------------------------

// Checks that SetImage saves the three photo fields on a real table, and
// leaves version alone - the SET expression and its placeholders really work.
func TestSetImageSavesThePhotoFields(t *testing.T) {
	repo, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1}

	err := repo.InsertProduct(ctx, product)
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	err = repo.SetImage(ctx, "prod_001", "products/prod_001/main.jpg", 48213, "2026-10-06T10:00:00Z")
	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	got, _, err := repo.GetProduct(ctx, "prod_001")
	if err != nil {
		t.Fatalf("get: %v", err)
	}

	if got.ImageKey != "products/prod_001/main.jpg" || got.ImageSize != 48213 || got.ImageUploadedAt != "2026-10-06T10:00:00Z" {
		t.Errorf("photo fields = %q, %d, %q; want the ones just saved", got.ImageKey, got.ImageSize, got.ImageUploadedAt)
	}

	if got.Version != 1 {
		t.Errorf("Version = %d, want 1 (unchanged)", got.Version)
	}
}

// ---------------------------------------------------------------------

// Checks that SetImage on a missing id answers ErrProductNotFound instead of
// creating a product that has nothing but a photo - attribute_exists(id).
func TestSetImageOnAMissingIDReturnsNotFound(t *testing.T) {
	repo, ctx := newTestRepository(t)

	err := repo.SetImage(ctx, "prod_999", "products/prod_999/main.jpg", 10, "2026-10-06T10:00:00Z")

	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("err = %v, want ErrProductNotFound", err)
	}

	_, exists, _ := repo.GetProduct(ctx, "prod_999")

	if exists {
		t.Error("prod_999 exists after SetImage, want no half-product created")
	}
}
