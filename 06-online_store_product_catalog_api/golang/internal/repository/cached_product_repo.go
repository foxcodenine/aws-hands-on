package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/settings"
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

// ---------------------------------------------------------------------
// This file adds caching around a product repository.
// When caching is enabled, reads check the cache before the repository.
// If the cache has no usable copy, reads use the repository instead.
// Successful writes try to remove outdated copies, even when caching is off.
//
// Reads: on a cache miss or error, read DynamoDB
// and keep a copy of the product if found.
//
//	handler ──GetProduct──▶ CachedProductRepository ──1. look──▶ cache
//	                                   │
//	                                   └──2. miss/error──▶ DynamoDB, then 3. keep a copy──▶ cache
//
// Writes save to DynamoDB first, then try to remove outdated cached copies.
// This InsertProduct example removes cached lists:
//
//	handler ──InsertProduct──▶ CachedProductRepository ──InsertProduct──▶ DynamoDB
//	                                      │
//	                                      └──Delete lists──▶ cache
// ---------------------------------------------------------------------

// listTTL keeps all-products and category lists for 30 minutes.
const listTTL = 30 * time.Minute

// allProductsKey is the cache key for the all-products list.
const allProductsKey = "products:all"

// ---------------------------------------------------------------------

// Store lists the product operations needed by CachedProductRepository.
// ProductRepository and MemoryProductRepository both provide these methods.
//
// Using api.ProductStore would make api and repository import each other,
// which Go does not allow.
type Store interface {
	// GetProduct finds a product by ID. The bool reports whether it was found.
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)

	// GetAllProducts returns the product list.
	GetAllProducts(ctx context.Context) ([]models.Product, error)

	// GetProductsByCategory returns products in the given category.
	GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error)

	// InsertProduct adds a new product and rejects duplicate IDs.
	InsertProduct(ctx context.Context, product models.Product) error

	// UpdateProduct updates a product only if its version matches.
	UpdateProduct(ctx context.Context, product models.Product) (models.Product, error)

	// SetImage updates only the product's photo details.
	SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error
}

// ---------------------------------------------------------------------

// CacheSettings supplies the current cache switch and product lifetime.
// Both settings.Settings and *settings.Refresher provide Current.
type CacheSettings interface {
	Current(ctx context.Context, now time.Time) settings.Settings
}

// ---------------------------------------------------------------------

// CachedProductRepository adds caching to a Store.
// It has the same methods, so callers do not need to manage the cache.
type CachedProductRepository struct {
	store    Store         // product repository: DynamoDB or in-memory
	cache    cache.Cache   // temporary JSON copies of products and lists
	settings CacheSettings // supplies the cache options for each read
}

// Check at build time that *CachedProductRepository has all methods required by Store.
// The build fails if a method is missing or its signature does not match.
var _ Store = (*CachedProductRepository)(nil)

// ---------------------------------------------------------------------

// NewCachedProductRepository adds caching around the given product store.
// It stores its dependencies without making requests or reading settings.
func NewCachedProductRepository(store Store, productCache cache.Cache, cacheSettings CacheSettings) *CachedProductRepository {
	return &CachedProductRepository{
		store:    store,
		cache:    productCache,
		settings: cacheSettings,
	}
}

// ---------------------------------------------------------------------

// GetProduct checks the cache when caching is enabled.
// On a miss or cache error, it reads the store and tries to cache the product.
// This is "cache-aside": the code reads and fills the cache itself.
func (r *CachedProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {

	// Step 1: check the settings. When caching is off, read the store directly.
	values := r.settings.Current(ctx, time.Now())

	if !values.CacheEnabled {
		return r.store.GetProduct(ctx, id)
	}

	// Step 2: time the read and try the cached copy. A usable copy is a hit.
	start := time.Now()

	var product models.Product

	if r.readCachedCopy(ctx, productKey(id), &product) {
		logCacheRead(productKey(id), "hit", start)

		return product, true, nil
	}

	// Step 3: no usable cached copy (a miss), so read the product store.
	product, found, err := r.store.GetProduct(ctx, id)

	logCacheRead(productKey(id), "miss", start)

	if err != nil {
		return models.Product{}, false, err
	}

	// No product found: return found = false without caching it.
	if !found {
		return models.Product{}, false, nil
	}

	// Step 4: try to cache the product for the configured TTL, then return it.
	// A cache-save failure is logged but does not fail this read.
	r.saveCachedCopy(ctx, productKey(id), product, values.ProductTTL)

	return product, true, nil
}

// ---------------------------------------------------------------------

// GetAllProducts uses the cache for the all-products list when caching is enabled.
// On a miss or cache error, it reads the store and tries to cache the list.
func (r *CachedProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	// Step 1: check the settings. When caching is off, read the store directly.
	values := r.settings.Current(ctx, time.Now())

	if !values.CacheEnabled {
		return r.store.GetAllProducts(ctx)
	}

	// Step 2: time the read and try the cached list. A usable copy is a hit.
	start := time.Now()

	var products []models.Product

	if r.readCachedCopy(ctx, allProductsKey, &products) {
		logCacheRead(allProductsKey, "hit", start)

		return products, nil
	}

	// Step 3: no usable cached copy (a miss), so read the product store.
	products, err := r.store.GetAllProducts(ctx)

	logCacheRead(allProductsKey, "miss", start)

	if err != nil {
		return nil, err
	}

	// Step 4: try to cache the list for listTTL (30 minutes), then return it.
	r.saveCachedCopy(ctx, allProductsKey, products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// GetProductsByCategory uses the cache for a category's list when caching is enabled.
// On a miss or cache error, it reads the store and tries to cache the list.
func (r *CachedProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	// Step 1: check the settings. When caching is off, read the store directly.
	values := r.settings.Current(ctx, time.Now())

	if !values.CacheEnabled {
		return r.store.GetProductsByCategory(ctx, category)
	}

	// Step 2: time the read and try the cached list for this category.
	start := time.Now()

	var products []models.Product

	if r.readCachedCopy(ctx, categoryKey(category), &products) {
		logCacheRead(categoryKey(category), "hit", start)

		return products, nil
	}

	// Step 3: no usable cached copy (a miss), so read the product store.
	products, err := r.store.GetProductsByCategory(ctx, category)

	logCacheRead(categoryKey(category), "miss", start)

	if err != nil {
		return nil, err
	}

	// Step 4: try to cache the list for listTTL (30 minutes), then return it.
	r.saveCachedCopy(ctx, categoryKey(category), products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// InsertProduct saves a new product, then tries to delete all cached lists.
// Those lists may not include the new product yet.
// The new product has no cached copy of its own to delete.
func (r *CachedProductRepository) InsertProduct(ctx context.Context, product models.Product) error {
	// Step 1: save the product in the store. If it fails, leave the cache alone.
	err := r.store.InsertProduct(ctx, product)

	if err != nil {
		return err
	}

	// Step 2: try to delete cached lists so the next read loads a fresh list.
	r.deleteCachedCopies(ctx, listKeys())

	return nil
}

// ---------------------------------------------------------------------

// UpdateProduct saves product changes, then tries to delete outdated cached copies.
// The product copy and lists may contain old details.
// A category change also affects both the old and new category lists.
func (r *CachedProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	// Step 1: update the product in the store. If it fails, leave the cache alone.
	updated, err := r.store.UpdateProduct(ctx, product)

	if err != nil {
		return models.Product{}, err
	}

	// Step 2: collect the keys for every list and this product's cached copy.
	keys := listKeys()
	keys = append(keys, productKey(product.ID))

	// Step 3: try to delete those copies, then return the updated product.
	r.deleteCachedCopies(ctx, keys)

	return updated, nil
}

// ---------------------------------------------------------------------

// SetImage saves a product's photo details, then tries to delete its cached copy
// and all cached lists, which may still contain the old photo details.
func (r *CachedProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	// Step 1: save the photo details in the store. If it fails, leave the cache alone.
	err := r.store.SetImage(ctx, id, key, size, uploadedAt)

	if err != nil {
		return err
	}

	// Step 2: collect the keys for every list and this product's cached copy.
	keys := listKeys()
	keys = append(keys, productKey(id))

	// Step 3: try to delete those copies.
	r.deleteCachedCopies(ctx, keys)

	return nil
}

// ---------------------------------------------------------------------

// productKey builds a cache key: "prod_001" becomes "product:prod_001".
// Reads, saves and deletes use the same key for that product's cached copy.
func productKey(id string) string {
	return "product:" + id
}

// ---------------------------------------------------------------------

// categoryKey builds a cache key for one category's product list.
// Example: "Electronics" becomes "products:category:Electronics".
func categoryKey(category string) string {
	return "products:category:" + category
}

// ---------------------------------------------------------------------

// listKeys returns the cache keys for the all-products list and each category's list.
// Writes use these keys to delete lists that may be out of date.
func listKeys() []string {
	// Step 1: start with the key for the all-products list.
	keys := []string{allProductsKey}

	// Step 2: add the list key for each allowed category.
	for _, category := range models.Categories() {
		keys = append(keys, categoryKey(category))
	}

	return keys
}

// ---------------------------------------------------------------------

// readCachedCopy decodes a cached JSON copy into value, which must be a pointer.
// It returns true for a usable copy; otherwise false so the caller can read the store.
func (r *CachedProductRepository) readCachedCopy(ctx context.Context, key string, value any) bool {
	// Step 1: read the cached value. Missing keys or cache errors count as a miss.
	cached, found, err := r.cache.Get(ctx, key)

	if err != nil {
		slog.Warn("cache read failed, using the database instead", "key", key, "err", err)

		return false
	}

	if !found {
		return false
	}

	// Step 2: decode the JSON into the supplied pointer, such as &product.
	err = json.Unmarshal([]byte(cached), value)

	if err != nil {
		slog.Warn("cached copy can't be read, using the database instead", "key", key, "err", err)

		return false
	}

	// Step 3: report a hit now that the copy was found and decoded.
	return true
}

// ---------------------------------------------------------------------

// saveCachedCopy tries to save value as cached JSON for ttl.
// Errors are logged rather than returned, so the caller can still use the store's data.
func (r *CachedProductRepository) saveCachedCopy(ctx context.Context, key string, value any, ttl time.Duration) {
	// Step 1: encode the product or product list as JSON.
	asJSON, err := json.Marshal(value)

	if err != nil {
		slog.Warn("can't prepare a copy for the cache", "key", key, "err", err)

		return
	}

	// Step 2: store the JSON as a string with the given TTL.
	err = r.cache.Set(ctx, key, string(asJSON), ttl)

	if err != nil {
		slog.Warn("cache save failed", "key", key, "err", err)
	}
}

// ---------------------------------------------------------------------

// deleteCachedCopies tries to delete cached copies after a successful write.
// A cache error is only logged: the product change is already saved.
func (r *CachedProductRepository) deleteCachedCopies(ctx context.Context, keys []string) {
	// Step 1: delete the cached copies for these keys.
	err := r.cache.Delete(ctx, keys...)

	// Step 2: log any error. Old copies may remain until their TTL expires.
	if err != nil {
		slog.Warn("cache delete failed, old copies stay until their TTL runs out", "keys", keys, "err", err)
	}
}

// ---------------------------------------------------------------------

// logCacheRead records the cache key, hit/miss result and elapsed time in milliseconds.
//
//	{"level":"INFO","msg":"cache read","key":"product:prod_001","result":"miss","ms":18.4}
//	{"level":"INFO","msg":"cache read","key":"product:prod_001","result":"hit","ms":1.2}
func logCacheRead(key, result string, start time.Time) {

	// Step 1: convert elapsed microseconds to milliseconds, keeping decimal places.
	ms := float64(time.Since(start).Microseconds()) / 1000

	// Step 2: write key, result and ms as INFO log fields.
	slog.Info("cache read", "key", key, "result", result, "ms", ms)
}
