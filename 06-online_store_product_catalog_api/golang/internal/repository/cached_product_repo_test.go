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
// and an in-memory cache, with the default settings: the cache on, as in
// lesson 6. It also returns the catalog and the cache themselves, so a test
// can look behind the wrapper's back.
func newCachedRepo() (*CachedProductRepository, *MemoryProductRepository, *cache.MemoryCache) {
	store := NewMemoryProductRepository()
	c := cache.NewMemoryCache()

	return NewCachedProductRepository(store, c, settings.NewFixedSettings(settings.Defaults)), store, c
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

// ttlCache writes down the TTL it was last given, so a test can check how long
// the wrapper asked for a copy to be kept. Get always misses.
type ttlCache struct {
	TTL time.Duration
}

func (c *ttlCache) Get(ctx context.Context, key string) (string, bool, error) {
	return "", false, nil
}

func (c *ttlCache) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	c.TTL = ttl

	return nil
}

func (c *ttlCache) Delete(ctx context.Context, keys ...string) error {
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
	repo := NewCachedProductRepository(NewMemoryProductRepository(), brokenCache{Err: errors.New("connection refused")}, settings.NewFixedSettings(settings.Defaults))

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
	repo := NewCachedProductRepository(NewMemoryProductRepository(), brokenCache{Err: errors.New("connection refused")}, settings.NewFixedSettings(settings.Defaults))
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

// Checks that with the cache switched off, a read gets the product from the
// catalog and keeps no copy in the cache.
func TestCachedGetProductWithTheCacheOff(t *testing.T) {
	// Arrange: the settings say the cache is off.
	store := NewMemoryProductRepository()
	c := cache.NewMemoryCache()
	off := settings.NewFixedSettings(settings.Settings{CacheOn: false})
	repo := NewCachedProductRepository(store, c, off)
	ctx := context.Background()

	// Act
	product, found, err := repo.GetProduct(ctx, "prod_001")

	// Assert: the product, and nothing in the cache.
	if err != nil || !found || product.ID != "prod_001" {
		t.Fatalf("GetProduct: found = %v, id %q, err = %v; want prod_001", found, product.ID, err)
	}

	_, cached, _ := c.Get(ctx, "product:prod_001")

	if cached {
		t.Error("prod_001 is in the cache, want no copy kept with the cache off")
	}
}

// ---------------------------------------------------------------------

// Checks that a product's copy is kept for as long as the settings say, not a
// fixed hour.
func TestCachedGetProductKeepsTheCopyForTheSettingsTTL(t *testing.T) {
	// Arrange: the settings say 2 minutes, and the cache writes down the TTL.
	c := &ttlCache{}
	twoMinutes := settings.NewFixedSettings(settings.Settings{CacheOn: true, ProductTTL: 2 * time.Minute})
	repo := NewCachedProductRepository(NewMemoryProductRepository(), c, twoMinutes)

	// Act: a miss, so the wrapper saves a copy.
	_, _, err := repo.GetProduct(context.Background(), "prod_001")

	// Assert
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}

	if c.TTL != 2*time.Minute {
		t.Errorf("TTL = %v, want 2m0s from the settings", c.TTL)
	}
}

// ---------------------------------------------------------------------

// Checks that a write still deletes the old copy while the cache is off.
// Otherwise, switching the cache back on would show the old version.
func TestCachedUpdateProductWithTheCacheOffStillDeletesTheOldCopy(t *testing.T) {
	// Arrange: an old copy of prod_001 in the cache, saved while the cache was
	// on, and the settings now say off.
	store := NewMemoryProductRepository()
	c := cache.NewMemoryCache()
	off := settings.NewFixedSettings(settings.Settings{CacheOn: false})
	repo := NewCachedProductRepository(store, c, off)
	ctx := context.Background()

	err := c.Set(ctx, "product:prod_001", "an old copy", time.Hour)

	if err != nil {
		t.Fatalf("save the old copy: %v", err)
	}

	product, _, err := store.GetProduct(ctx, "prod_001")

	if err != nil {
		t.Fatalf("read prod_001: %v", err)
	}

	// Act: change the product through the wrapper.
	product.Title = "Changed while the cache was off"

	_, err = repo.UpdateProduct(ctx, product)

	if err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}

	// Assert: the old copy is gone.
	_, cached, _ := c.Get(ctx, "product:prod_001")

	if cached {
		t.Error("the old copy of prod_001 is still in the cache, want it deleted")
	}
}
