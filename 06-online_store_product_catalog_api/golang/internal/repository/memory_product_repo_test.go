//go:build !integration

package repository

import (
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"testing"
)

// The match is exact, like the DynamoDB query on category-index, so the tests
// see the same behaviour as the deployed API.
func TestGetProductsByCategoryIsExactMatch(t *testing.T) {
	r := NewMemoryProductRepository()

	got, _ := r.GetProductsByCategory(context.Background(), "Electronics")
	if len(got) != 2 {
		t.Errorf("Electronics: got %d products, want 2", len(got))
	}

	got, _ = r.GetProductsByCategory(context.Background(), "electronics")
	if len(got) != 0 {
		t.Errorf("electronics: got %d products, want 0", len(got))
	}
}

// ---------------------------------------------------------------------

// No matches must be an empty slice, not nil: nil turns into JSON null, and the
// API should answer [].
func TestGetProductsByCategoryReturnsEmptyNotNil(t *testing.T) {
	r := NewMemoryProductRepository()

	got, _ := r.GetProductsByCategory(context.Background(), "Toys")

	if got == nil {
		t.Error("got nil, want an empty slice")
	}
	if len(got) != 0 {
		t.Errorf("got %d products, want 0", len(got))
	}
}

// ---------------------------------------------------------------------

// SetImage saves the three photo fields and leaves version alone, like the
// DynamoDB version's SET.
func TestSetImageSavesThePhotoFields(t *testing.T) {
	// Arrange
	r := NewMemoryProductRepository()
	ctx := context.Background()

	// Act
	err := r.SetImage(ctx, "prod_001", "products/prod_001/main.jpg", 2048, "2026-10-06T10:00:00Z")

	// Assert
	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	got, _, _ := r.GetProduct(ctx, "prod_001")

	if got.ImageKey != "products/prod_001/main.jpg" {
		t.Errorf("ImageKey = %q, want products/prod_001/main.jpg", got.ImageKey)
	}

	if got.ImageSize != 2048 {
		t.Errorf("ImageSize = %d, want 2048", got.ImageSize)
	}

	if got.ImageUploadedAt != "2026-10-06T10:00:00Z" {
		t.Errorf("ImageUploadedAt = %q, want 2026-10-06T10:00:00Z", got.ImageUploadedAt)
	}

	if got.Version != 1 {
		t.Errorf("Version = %d, want 1 (a photo doesn't change the version)", got.Version)
	}
}

// ---------------------------------------------------------------------

// A photo for a product that doesn't exist is an error, and creates nothing.
func TestSetImageOnMissingProductReturnsNotFound(t *testing.T) {
	r := NewMemoryProductRepository()
	ctx := context.Background()

	err := r.SetImage(ctx, "prod_999", "products/prod_999/main.jpg", 2048, "2026-10-06T10:00:00Z")

	if !errors.Is(err, ErrProductNotFound) {
		t.Errorf("err = %v, want ErrProductNotFound", err)
	}

	_, found, _ := r.GetProduct(ctx, "prod_999")

	if found {
		t.Error("prod_999 exists now, want it not created")
	}
}

// ---------------------------------------------------------------------

// A PUT after a photo keeps the photo: the PUT body never has the photo
// fields, and the update must not wipe them.
func TestUpdateProductKeepsThePhoto(t *testing.T) {
	// Arrange: prod_001 gets a photo first.
	r := NewMemoryProductRepository()
	ctx := context.Background()

	err := r.SetImage(ctx, "prod_001", "products/prod_001/main.jpg", 2048, "2026-10-06T10:00:00Z")

	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	// Act: a PUT with new values and no photo fields, as a client sends it.
	update := models.Product{
		ID:          "prod_001",
		Title:       "Wireless Headphones Pro",
		Category:    "Electronics",
		Description: "Over-ear headphones with active noise cancellation",
		Price:       249.99,
		Version:     1,
	}

	updated, err := r.UpdateProduct(ctx, update)

	// Assert
	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	if updated.ImageKey != "products/prod_001/main.jpg" {
		t.Errorf("ImageKey = %q after the PUT, want the photo kept", updated.ImageKey)
	}

	if updated.ImageSize != 2048 {
		t.Errorf("ImageSize = %d after the PUT, want 2048", updated.ImageSize)
	}

	if updated.Title != "Wireless Headphones Pro" {
		t.Errorf("Title = %q, want the PUT's new title", updated.Title)
	}
}
