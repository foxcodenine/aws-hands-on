package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
)

// This line only checks, when the code compiles, that *MemoryProductRepository
// has all of Store's methods (Store is in cached_product_repo.go).
var _ Store = (*MemoryProductRepository)(nil)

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
			{ID: "prod_001", Title: "Wireless Headphones", Category: "Electronics", Price: 199.99, Version: 1,
				Description: "Over-ear headphones with active noise cancellation"},
			{ID: "prod_002", Title: "USB-C Cable", Category: "Electronics", Price: 12.99, Version: 1,
				Description: "Two meter braided charging cable"},
			{ID: "prod_003", Title: "Ceramic Mug", Category: "Home", Price: 8.49, Version: 1,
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

// UpdateProduct replaces an existing product's values - the same rules as the
// DynamoDB version: ErrProductNotFound for a missing id, ErrVersionConflict for
// a stale version.
func (r *MemoryProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	for i, existing := range r.products {

		if existing.ID != product.ID {
			continue
		}

		// Step 1: the client must have read the current version.
		if existing.Version != product.Version {
			return models.Product{}, ErrVersionConflict
		}

		// Step 2: keep when and by whom it was created, and move the version on.
		product.CreatedAt = existing.CreatedAt
		product.CreatedBy = existing.CreatedBy
		product.Version = existing.Version + 1

		// Step 3: keep the photo. A PUT never sends the photo fields, and the
		// DynamoDB SET leaves them alone, so this copy must too.
		product.ImageKey = existing.ImageKey
		product.ImageSize = existing.ImageSize
		product.ImageUploadedAt = existing.ImageUploadedAt

		r.products[i] = product

		return product, nil
	}

	return models.Product{}, ErrProductNotFound
}

// ---------------------------------------------------------------------

// SetImage saves a product's photo details - the same rules as the DynamoDB
// version: only the three image fields change, never version, and a missing
// product gives ErrProductNotFound instead of creating one.
func (r *MemoryProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	for i := range r.products {

		if r.products[i].ID != id {
			continue
		}

		r.products[i].ImageKey = key
		r.products[i].ImageSize = size
		r.products[i].ImageUploadedAt = uploadedAt

		return nil
	}

	return ErrProductNotFound
}

// ---------------------------------------------------------------------
