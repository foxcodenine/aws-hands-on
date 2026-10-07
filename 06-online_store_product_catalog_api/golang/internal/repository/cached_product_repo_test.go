//go:build !integration

package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"errors"
	"testing"
	"time"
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

// brokenCache stands in for a cache that's down: every method returns Err. A
// plain struct, like brokenStore in the api tests.
type brokenCache struct {
	Err error
}

func (c brokenCache) Get(ctx context.Context, key string) (string, bool, error) {
	return "", false, c.Err
}

func (c brokenCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return c.Err
}

func (c brokenCache) Delete(ctx context.Context, keys ...string) error {
	return c.Err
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

// ---------------------------------------------------------------------

// Checks that a cache that's down doesn't break the request: GetProduct still
// answers, straight from the real repository. The cache must never become the
// one thing that takes the API down.
func TestCachedGetProductStillAnswersWhenTheCacheIsDown(t *testing.T) {
	repo := NewCachedProductRepository(NewMemoryProductRepository(), brokenCache{Err: errors.New("connection refused")})

	product, found, err := repo.GetProduct(context.Background(), "prod_001")

	if err != nil {
		t.Fatalf("GetProduct = %v, want no error with the cache down", err)
	}

	if !found || product.ID != "prod_001" {
		t.Errorf("got found = %v, id %q; want prod_001 from the real repository", found, product.ID)
	}
}

// ---------------------------------------------------------------------

// Checks that a second read of the full list comes from the cache: a product
// added to the catalog behind the cache's back isn't in it.
func TestCachedGetAllProductsServesASecondReadFromTheCache(t *testing.T) {
	repo, store, _ := newCachedRepo()
	ctx := context.Background()

	first, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("first read: %v", err)
	}

	err = store.InsertProduct(ctx, models.Product{ID: "prod_004", Title: "Added behind the cache", Category: "Home", Version: 1})

	if err != nil {
		t.Fatalf("add to the catalog: %v", err)
	}

	second, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("second read: %v", err)
	}

	if len(second) != len(first) {
		t.Errorf("got %d products, want the cached %d - the second read didn't come from the cache", len(second), len(first))
	}
}

// ---------------------------------------------------------------------

// Checks the same for one category's list, and that each category is kept
// under its own key: Home's list isn't Electronics' copy.
func TestCachedGetProductsByCategoryServesASecondReadFromTheCache(t *testing.T) {
	repo, store, _ := newCachedRepo()
	ctx := context.Background()

	first, err := repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("first read: %v", err)
	}

	err = store.InsertProduct(ctx, models.Product{ID: "prod_004", Title: "Added behind the cache", Category: "Electronics", Version: 1})

	if err != nil {
		t.Fatalf("add to the catalog: %v", err)
	}

	second, err := repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("second read: %v", err)
	}

	if len(second) != len(first) {
		t.Errorf("got %d Electronics products, want the cached %d", len(second), len(first))
	}

	home, err := repo.GetProductsByCategory(ctx, "Home")

	if err != nil {
		t.Fatalf("read Home: %v", err)
	}

	if len(home) != 1 || home[0].Category != "Home" {
		t.Errorf("Home = %v, want its own list of one Home product", home)
	}
}

// ---------------------------------------------------------------------

// Checks that the lists still answer when the cache is down.
func TestCachedListsStillAnswerWhenTheCacheIsDown(t *testing.T) {
	repo := NewCachedProductRepository(NewMemoryProductRepository(), brokenCache{Err: errors.New("connection refused")})
	ctx := context.Background()

	all, err := repo.GetAllProducts(ctx)

	if err != nil || len(all) != 3 {
		t.Errorf("GetAllProducts: %d products, err = %v; want 3 and no error", len(all), err)
	}

	home, err := repo.GetProductsByCategory(ctx, "Home")

	if err != nil || len(home) != 1 {
		t.Errorf("GetProductsByCategory(Home): %d products, err = %v; want 1 and no error", len(home), err)
	}
}
