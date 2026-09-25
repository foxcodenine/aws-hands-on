package repository

import "testing"

// ?category=electronics should find the products stored as "Electronics".
func TestGetProductsByCategoryIgnoresCase(t *testing.T) {
	r := NewProductRepository()

	got := r.GetProductsByCategory("electronics")

	if len(got) != 2 {
		t.Errorf("got %d products, want 2", len(got))
	}
}

// ---------------------------------------------------------------------

// No matches must be an empty slice, not nil: nil turns into JSON null, and the
// API should answer [].
func TestGetProductsByCategoryReturnsEmptyNotNil(t *testing.T) {
	r := NewProductRepository()

	got := r.GetProductsByCategory("Toys")

	if got == nil {
		t.Error("got nil, want an empty slice")
	}
	if len(got) != 0 {
		t.Errorf("got %d products, want 0", len(got))
	}
}
