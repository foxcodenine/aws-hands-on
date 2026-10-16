package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
)

// MemoryProductRepository stores products in memory for unit tests.
// It follows the same product rules as the DynamoDB repository, without AWS calls.
type MemoryProductRepository struct {
	products []models.Product // in-memory product list
}

// Check at build time that *MemoryProductRepository has all methods required by Store.
// The build fails if a method is missing or its signature does not match.
var _ Store = (*MemoryProductRepository)(nil)

// ---------------------------------------------------------------------

// NewMemoryProductRepository creates a repository with three sample products.
// Each call starts with a fresh product list for tests.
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

// GetProduct finds a product in memory using its ID.
// A missing product returns found = false and no error.
func (r *MemoryProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	for _, product := range r.products {
		if product.ID == id {
			return product, true, nil
		}
	}
	return models.Product{}, false, nil
}

// ---------------------------------------------------------------------

// GetAllProducts returns all products currently stored in memory.
func (r *MemoryProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return r.products, nil
}

// ---------------------------------------------------------------------

// GetProductsByCategory returns in-memory products in the given category.
// The match is case-sensitive: "electronics" does not match "Electronics".
func (r *MemoryProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	// Step 1: use an empty slice so an empty result encodes as JSON [], not null.
	matches := []models.Product{}

	// Step 2: add each product whose category matches.
	for _, product := range r.products {
		if product.Category == category {
			matches = append(matches, product)
		}
	}

	return matches, nil
}

// ---------------------------------------------------------------------

// InsertProduct adds a product to memory.
// If the ID already exists, it returns ErrProductExists.
func (r *MemoryProductRepository) InsertProduct(ctx context.Context, product models.Product) error {
	// Step 1: check whether a product already uses this ID.
	// This in-memory lookup cannot fail, so its error result is ignored.
	_, exists, _ := r.GetProduct(ctx, product.ID)

	if exists {
		return ErrProductExists
	}

	// Step 2: add the new product to the in-memory list.
	r.products = append(r.products, product)

	return nil
}

// ---------------------------------------------------------------------

// UpdateProduct updates an existing product in memory.
// Missing IDs return ErrProductNotFound; version mismatches return ErrVersionConflict.
func (r *MemoryProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	// Step 1: find the product with this ID.
	for index, existing := range r.products {

		if existing.ID != product.ID {
			continue
		}

		// Step 2: require the same version as the stored product.
		if existing.Version != product.Version {
			return models.Product{}, ErrVersionConflict
		}

		// Step 3: keep the original creation details and increase the version.
		product.CreatedAt = existing.CreatedAt
		product.CreatedBy = existing.CreatedBy
		product.Version = existing.Version + 1

		// Step 4: keep the photo details; editing product data must not replace them.
		product.ImageKey = existing.ImageKey
		product.ImageSize = existing.ImageSize
		product.ImageUploadedAt = existing.ImageUploadedAt

		// Step 5: replace the stored product and return the updated value.
		r.products[index] = product

		return product, nil
	}

	// No product matched this ID.
	return models.Product{}, ErrProductNotFound
}

// ---------------------------------------------------------------------

// SetImage updates a product's photo details in memory.
// Only the S3 key, size and upload time change; version stays the same.
// A missing product returns ErrProductNotFound.
func (r *MemoryProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	// Step 1: find the product with this ID.
	for index := range r.products {

		if r.products[index].ID != id {
			continue
		}

		// Step 2: save the photo details on the matching product.
		r.products[index].ImageKey = key
		r.products[index].ImageSize = size
		r.products[index].ImageUploadedAt = uploadedAt

		return nil
	}

	// No product matched this ID.
	return ErrProductNotFound
}

// ---------------------------------------------------------------------
