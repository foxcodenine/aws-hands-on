//go:build unit

package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/settings"
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// ---------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------

// newCachedRepo puts the cached repository in front of the in-memory catalog
// and an in-memory cache. It also returns the catalog and cache, so a test
// can look behind the wrapper's back.
func newCachedRepo() (*CachedProductRepository, *MemoryProductRepository, *cache.MemoryCache) {
	store := NewMemoryProductRepository()
	c := cache.NewMemoryCache()

	return NewCachedProductRepository(store, c, settings.Defaults()), store, c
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

// recordingCache counts reads and saves, and records the last TTL. Get always misses.
type recordingCache struct {
	GetCalls int
	SetCalls int
	TTL      time.Duration
}

func (c *recordingCache) Get(ctx context.Context, key string) (string, bool, error) {
	c.GetCalls++

	return "", false, nil
}

func (c *recordingCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	c.SetCalls++
	c.TTL = ttl

	return nil
}

func (c *recordingCache) Delete(ctx context.Context, keys ...string) error {
	return nil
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
	store := NewMemoryProductRepository()
	c := brokenCache{Err: errors.New("connection refused")}
	repo := NewCachedProductRepository(store, c, settings.Defaults())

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
	store := NewMemoryProductRepository()
	c := brokenCache{Err: errors.New("connection refused")}
	repo := NewCachedProductRepository(store, c, settings.Defaults())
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

// ---------------------------------------------------------------------

// Checks that an update clears the product copy and cached lists.
// A category change must refresh both the old and new category lists.
func TestCachedUpdateProductForgetsTheOldCopyAndLists(t *testing.T) {
	// Arrange: cache the product, full list and both category lists.
	repo, _, _ := newCachedRepo()
	ctx := context.Background()

	product, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil || !found {
		t.Fatalf("first read: found = %v, err = %v", found, err)
	}

	_, err = repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("cache the full list: %v", err)
	}

	for _, category := range []string{"Electronics", "Home"} {
		_, err = repo.GetProductsByCategory(ctx, category)

		if err != nil {
			t.Fatalf("cache %s: %v", category, err)
		}
	}

	// Act: change the details and move the product from Electronics to Home.
	product.Title = "Changed through the wrapper"
	product.Price = 249.99
	product.Category = "Home"

	updated, err := repo.UpdateProduct(ctx, product)

	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	// Assert: the product and lists show the updated details and category.
	again, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil || !found {
		t.Fatalf("second read: found = %v, err = %v", found, err)
	}

	if again != updated {
		t.Errorf("product = %+v, want %+v", again, updated)
	}

	all, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("read the full list: %v", err)
	}

	if len(all) != 3 || !slices.Contains(all, updated) {
		t.Errorf("full list = %+v, want 3 products including the updated product", all)
	}

	electronics, err := repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("read Electronics: %v", err)
	}

	if len(electronics) != 1 || electronics[0].ID != "prod_002" {
		t.Errorf("Electronics = %+v, want only prod_002 after moving prod_001", electronics)
	}

	home, err := repo.GetProductsByCategory(ctx, "Home")

	if err != nil {
		t.Fatalf("read Home: %v", err)
	}

	if len(home) != 2 || !slices.Contains(home, updated) {
		t.Errorf("Home = %+v, want 2 products including the updated product", home)
	}
}

// ---------------------------------------------------------------------

// Checks that a POST through the wrapper forgets the lists: the new product
// shows up in the full list and in its category's list.
func TestCachedInsertProductForgetsTheLists(t *testing.T) {
	repo, _, _ := newCachedRepo()
	ctx := context.Background()

	_, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("first read of the full list: %v", err)
	}

	_, err = repo.GetProductsByCategory(ctx, "Home")

	if err != nil {
		t.Fatalf("first read of Home: %v", err)
	}

	err = repo.InsertProduct(ctx, models.Product{ID: "prod_004", Title: "Added through the wrapper", Category: "Home", Version: 1})

	if err != nil {
		t.Fatalf("InsertProduct: %v", err)
	}

	all, err := repo.GetAllProducts(ctx)

	if err != nil || len(all) != 4 {
		t.Errorf("full list: %d products, err = %v; want 4 - the old list wasn't forgotten", len(all), err)
	}

	home, err := repo.GetProductsByCategory(ctx, "Home")

	if err != nil || len(home) != 2 {
		t.Errorf("Home: %d products, err = %v; want 2 - the old list wasn't forgotten", len(home), err)
	}
}

// ---------------------------------------------------------------------

// Checks that a new photo appears in the product, full list and category list.
func TestCachedSetImageForgetsTheOldCopyAndLists(t *testing.T) {
	// Arrange: cache the product and the lists containing it.
	repo, _, _ := newCachedRepo()
	ctx := context.Background()

	_, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil || !found {
		t.Fatalf("first read: found = %v, err = %v", found, err)
	}

	_, err = repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("cache the full list: %v", err)
	}

	_, err = repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("cache Electronics: %v", err)
	}

	// Act: save the photo through the wrapper.
	err = repo.SetImage(ctx, "prod_001", "products/prod_001/main.jpg", 48213, "2026-10-08T10:00:00Z")

	if err != nil {
		t.Fatalf("SetImage: %v", err)
	}

	// Assert: the product and both lists show all three photo fields.
	again, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil || !found {
		t.Fatalf("second read: found = %v, err = %v", found, err)
	}

	if again.ImageKey != "products/prod_001/main.jpg" {
		t.Errorf("ImageKey = %q, want the new photo - the old copy wasn't forgotten", again.ImageKey)
	}

	if again.ImageSize != 48213 {
		t.Errorf("ImageSize = %d, want 48213", again.ImageSize)
	}

	if again.ImageUploadedAt != "2026-10-08T10:00:00Z" {
		t.Errorf("ImageUploadedAt = %q, want 2026-10-08T10:00:00Z", again.ImageUploadedAt)
	}

	all, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("read the full list: %v", err)
	}

	if len(all) != 3 || !slices.Contains(all, again) {
		t.Errorf("full list = %+v, want 3 products including the product with its new photo", all)
	}

	electronics, err := repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("read Electronics: %v", err)
	}

	if len(electronics) != 2 || !slices.Contains(electronics, again) {
		t.Errorf("Electronics = %+v, want 2 products including the product with its new photo", electronics)
	}
}

// ---------------------------------------------------------------------

// Checks that product copies use the configured lifetime.
func TestCachedGetProductUsesConfiguredTTL(t *testing.T) {
	// Arrange: the cache records the TTL passed when saving a copy.
	values := settings.Defaults()
	values.ProductTTL = 10 * time.Minute
	c := &recordingCache{}
	repo := NewCachedProductRepository(NewMemoryProductRepository(), c, values)

	// Act: a miss, so the wrapper saves a copy.
	_, _, err := repo.GetProduct(context.Background(), "prod_001")

	// Assert
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}

	if c.TTL != 10*time.Minute {
		t.Errorf("TTL = %v, want 10m0s", c.TTL)
	}
}

// ---------------------------------------------------------------------

func TestCachedReadsSkipCacheWhenDisabled(t *testing.T) {
	// Arrange: pass a pointer so the test can change settings between calls.
	values := settings.Defaults()
	c := &recordingCache{}
	repo := NewCachedProductRepository(NewMemoryProductRepository(), c, &values)
	ctx := context.Background()

	// Act: turn caching off after creating the repository.
	values.CacheEnabled = false
	product, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}

	all, err := repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("GetAllProducts: %v", err)
	}

	electronics, err := repo.GetProductsByCategory(ctx, "Electronics")

	if err != nil {
		t.Fatalf("GetProductsByCategory: %v", err)
	}

	// Assert: the store answered all three reads without cache reads or saves.
	if !found || product.ID != "prod_001" {
		t.Errorf("product: found = %v, id = %q; want prod_001", found, product.ID)
	}

	if len(all) != 3 || len(electronics) != 2 {
		t.Errorf("all = %d, Electronics = %d; want 3 and 2 products", len(all), len(electronics))
	}

	if c.GetCalls != 0 || c.SetCalls != 0 {
		t.Errorf("cache reads = %d, saves = %d; want neither while caching is off", c.GetCalls, c.SetCalls)
	}
}

// ---------------------------------------------------------------------

func TestCachedListsKeepThirtyMinuteTTL(t *testing.T) {
	// Arrange: the product TTL differs from the list lifetime.
	values := settings.Defaults()
	values.ProductTTL = 10 * time.Minute
	c := &recordingCache{}
	repo := NewCachedProductRepository(NewMemoryProductRepository(), c, values)
	ctx := context.Background()

	// Act
	_, err := repo.GetAllProducts(ctx)

	// Assert
	if err != nil {
		t.Fatalf("GetAllProducts: %v", err)
	}

	if c.TTL != 30*time.Minute || c.SetCalls != 1 {
		t.Errorf("all-products TTL = %v, saves = %d; want 30m0s and 1 save", c.TTL, c.SetCalls)
	}

	// Act
	_, err = repo.GetProductsByCategory(ctx, "Electronics")

	// Assert
	if err != nil {
		t.Fatalf("GetProductsByCategory: %v", err)
	}

	if c.TTL != 30*time.Minute || c.SetCalls != 2 {
		t.Errorf("category TTL = %v, saves = %d; want 30m0s and 2 saves", c.TTL, c.SetCalls)
	}
}

// ---------------------------------------------------------------------

func TestCachedUpdateInvalidatesWhileCachingDisabled(t *testing.T) {
	// Arrange: cache a product, the full list and every category list.
	values := settings.Defaults()
	c := cache.NewMemoryCache()
	repo := NewCachedProductRepository(NewMemoryProductRepository(), c, &values)
	ctx := context.Background()
	product, found, err := repo.GetProduct(ctx, "prod_001")

	if err != nil || !found {
		t.Fatalf("cache product: found = %v, err = %v", found, err)
	}

	_, err = repo.GetAllProducts(ctx)

	if err != nil {
		t.Fatalf("cache all products: %v", err)
	}

	for _, category := range models.Categories() {
		_, err = repo.GetProductsByCategory(ctx, category)

		if err != nil {
			t.Fatalf("cache %s: %v", category, err)
		}
	}

	// Act: disable caching, then update the product through the repository.
	values.CacheEnabled = false
	product.Title = "Changed while caching was off"
	updated, err := repo.UpdateProduct(ctx, product)

	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	// Assert: the product copy and all lists were still deleted.
	keys := listKeys()
	keys = append(keys, productKey(product.ID))

	for _, key := range keys {
		_, cached, err := c.Get(ctx, key)

		if err != nil {
			t.Fatalf("check %s: %v", key, err)
		}

		if cached {
			t.Errorf("%s was not deleted while caching was off", key)
		}
	}

	// Act: enable caching again and read the product.
	values.CacheEnabled = true
	again, found, err := repo.GetProduct(ctx, product.ID)

	// Assert: the old cached product cannot reappear.
	if err != nil || !found {
		t.Fatalf("read after enabling caching: found = %v, err = %v", found, err)
	}

	if again != updated {
		t.Errorf("got %+v, want the updated product %+v", again, updated)
	}
}
