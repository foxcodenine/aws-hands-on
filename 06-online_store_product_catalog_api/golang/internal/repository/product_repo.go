package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"strings"
)

// ProductRepository holds the catalog in memory, like the course's catalog.py.
// A later lesson replaces it with DynamoDB.
type ProductRepository struct {
	products []models.Product
}

// ---------------------------------------------------------------------

// NewProductRepository returns a repository with the course's three products.
func NewProductRepository() *ProductRepository {
	return &ProductRepository{
		products: []models.Product{
			{ID: "prod_001", Name: "Wireless Headphones", Price: 199.99, Category: "Electronics"},
			{ID: "prod_002", Name: "USB-C Cable", Price: 12.99, Category: "Electronics"},
			{ID: "prod_003", Name: "Ceramic Mug", Price: 8.49, Category: "Home Goods"},
		},
	}
}

// ---------------------------------------------------------------------

// GetProduct returns the product with this id. The bool is false when there is
// no such product, the same "comma ok" style as reading from a Go map.
func (r *ProductRepository) GetProduct(id string) (models.Product, bool) {
	for _, p := range r.products {
		if p.ID == id {
			return p, true
		}
	}
	return models.Product{}, false
}

// ---------------------------------------------------------------------

// GetAllProducts returns every product in the catalog.
func (r *ProductRepository) GetAllProducts() []models.Product {
	return r.products
}

// ---------------------------------------------------------------------

// GetProductsByCategory returns the products in a category, ignoring case, so
// "electronics" matches "Electronics".
func (r *ProductRepository) GetProductsByCategory(category string) []models.Product {
	// Start from an empty slice, not nil: nil turns into JSON null, and an API
	// with no matches should answer [] instead.
	matches := []models.Product{}

	for _, p := range r.products {
		if strings.EqualFold(p.Category, category) {
			matches = append(matches, p)
		}
	}
	return matches
}

// ---------------------------------------------------------------------
