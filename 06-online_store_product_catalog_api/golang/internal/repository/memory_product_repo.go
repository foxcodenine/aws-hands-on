package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
)

// MemoryProductRepository holds the catalog in memory, like the course's catalog.py.
// The Lambdas move to DynamoDB; this stays as the test data.
//
// Its methods take a ctx and return an error only so they match the DynamoDB
// version, where a call can actually fail. Here they never do.
type MemoryProductRepository struct {
	products []models.Product
}

// ---------------------------------------------------------------------

// NewMemoryProductRepository returns a repository with the course's three products.
func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{
		products: []models.Product{
			{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99,
				Description: "Over-ear headphones with active noise cancellation"},
			{ID: "prod_002", Title: "USB-C Cable", Category: "Electronics", Price: 12.99,
				Description: "Two meter braided charging cable"},
			{ID: "prod_003", Title: "Ceramic Mug", Category: "Home", Price: 8.49,
				Description: "Twelve ounce stoneware mug"},
		},
	}
}

// ---------------------------------------------------------------------

// GetProduct returns the product with this id. The bool is false when there is
// no such product, the same "comma ok" style as reading from a Go map.
func (r *MemoryProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	for _, p := range r.products {
		if p.ID == id {
			return p, true, nil
		}
	}
	return models.Product{}, false, nil
}

// ---------------------------------------------------------------------

// GetAllProducts returns every product in the catalog.
func (r *MemoryProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return r.products, nil
}

// ---------------------------------------------------------------------

// GetProductsByCategory returns the products in a category. The match is exact,
// the same as the DynamoDB query: "electronics" doesn't find "Electronics".
func (r *MemoryProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	// Start from an empty slice, not nil: nil turns into JSON null, and an API
	// with no matches should answer [] instead.
	matches := []models.Product{}

	for _, p := range r.products {
		if p.Category == category {
			matches = append(matches, p)
		}
	}
	return matches, nil
}

// ---------------------------------------------------------------------

// InsertProduct adds a product, or returns ErrProductExists if the id is taken -
// the same rule as the DynamoDB version.
func (r *MemoryProductRepository) InsertProduct(ctx context.Context, product models.Product) error {
	// Step 1: refuse an id that's already taken.
	_, exists, _ := r.GetProduct(ctx, product.ID)

	if exists {
		return ErrProductExists
	}

	// Step 2: add it.
	r.products = append(r.products, product)

	return nil
}

// ---------------------------------------------------------------------
