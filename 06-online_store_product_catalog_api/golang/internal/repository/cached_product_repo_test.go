//go:build !integration

package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"context"
	"testing"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newCachedRepo puts the cached repository in front of the in-memory catalog
// and an in-memory cache. It also returns the catalog and the cache
// themselves, so a test can look behind the wrapper's back.
func newCachedRepo() (*CachedProductRepository, *MemoryProductRepository, *cache.MemoryCache) {
	store := NewMemoryProductRepository()
	c := cache.NewMemoryCache()

	return NewCachedProductRepository(store, c), store, c
}

// ---------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------

// Checks that a second read comes from the cache, not the real repository. To
// prove it, the product is changed in the catalog behind the cache's back
// after the first read: the second read still gets the old copy.
func TestCachedGetProductServesASecondReadFromTheCache(t *testing.T) {
	// Arrange
	repo, store, _ := newCachedRepo()
	ctx := context.Background()

	// Act: the first read is a miss, so it reads the catalog and keeps a copy.
	first, _, err := repo.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatalf("first read: %v", err)
	}

	// ...then the product changes in the catalog, without the cache knowing.
	changed := first
	changed.Title = "Changed behind the cache"

	_, err = store.UpdateProduct(ctx, changed)

	if err != nil {
		t.Fatalf("change the catalog: %v", err)
	}

	second, found, err := repo.GetProduct(ctx, "prod_001")

	// Assert: the second read is the cached copy, with the old title.
	if err != nil || !found {
		t.Fatalf("second read: found = %v, err = %v", found, err)
	}

	if second.Title != first.Title {
		t.Errorf("Title = %q, want the cached %q - the second read didn't come from the cache", second.Title, first.Title)
	}
}

// ---------------------------------------------------------------------

// Checks that a product that doesn't exist isn't kept in the cache.
func TestCachedGetProductDoesNotKeepAMissingProduct(t *testing.T) {
	repo, _, c := newCachedRepo()
	ctx := context.Background()

	_, found, err := repo.GetProduct(ctx, "prod_999")

	if err != nil || found {
		t.Fatalf("GetProduct(prod_999): found = %v, err = %v; want not found", found, err)
	}

	_, cached, _ := c.Get(ctx, "product:prod_999")

	if cached {
		t.Error("prod_999 is in the cache, want nothing kept for a missing product")
	}
}
