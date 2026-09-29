//go:build !integration

package repository

import (
	"context"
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
