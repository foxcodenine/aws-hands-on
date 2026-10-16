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
// CachedProductRepository is a wrapper around the real repository:
// ProductRepository, which talks to DynamoDB. It has the same six methods, so
// the handlers use it without knowing a cache is there. Every call goes through
// it on its way to DynamoDB.
//
// Reads look in the cache first, and only ask DynamoDB on a miss:
//
//	handler ──GetProduct──▶ CachedProductRepository ──1. look──▶ cache
//	                                   │
//	                                   └──2. on a miss──▶ DynamoDB, then 3. keep a copy──▶ cache
//
// Writes go to DynamoDB, then delete the cached copies they made out of date:
//
//	handler ──InsertProduct──▶ CachedProductRepository ──InsertProduct──▶ DynamoDB
//	                                      │
//	                                      └──Delete lists──▶ cache
//
// In the unit tests, the real repository is the in-memory catalog, and the
// cache is MemoryCache.
// ---------------------------------------------------------------------

// Store is what CachedProductRepository wraps: anything with a repository's
// six methods - ProductRepository in the Lambdas, MemoryProductRepository in
// the tests.
//
// It's the same list as api.ProductStore. It can't just use that one: the api
// package already imports this package, and Go doesn't allow two packages to
// import each other.
type Store interface {
	GetProduct(ctx context.Context, id string) (models.Product, bool, error)
	GetAllProducts(ctx context.Context) ([]models.Product, error)
	GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error)
	InsertProduct(ctx context.Context, product models.Product) error
	UpdateProduct(ctx context.Context, product models.Product) (models.Product, error)
	SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error
}

// This line only checks, when the code compiles, that *CachedProductRepository
// has all of Store's methods - the same check as for MemoryCache.
var _ Store = (*CachedProductRepository)(nil)

// ---------------------------------------------------------------------

// CachedProductRepository sits in front of a real repository and has the same
// methods, so the handlers can use it without knowing it's there. The three
// reads are cached; the three writes delete the copies they make out of date.
type CachedProductRepository struct {
	store    Store                    // the real repository: DynamoDB, or the in-memory one in tests
	cache    cache.Cache              // where the copies are kept
	settings *settings.CachedSettings // cache on or off, and how long to keep a product
}

// ---------------------------------------------------------------------

func NewCachedProductRepository(store Store, c cache.Cache, s *settings.CachedSettings) *CachedProductRepository {
	return &CachedProductRepository{store: store, cache: c, settings: s}
}

// ---------------------------------------------------------------------

// productKey is a small helper that gives the name a product is saved under in
// the cache. The cache works like a big map: every copy is stored under a
// name, its "key". For prod_001 the key is "product:prod_001".
//
// It's a function so the key is built in one place only: GetProduct uses it to
// read and save the copy, and when a product changes, the same key is used to
// delete it.
func productKey(id string) string {
	return "product:" + id
}

// ---------------------------------------------------------------------

// GetProduct finds one product, asking the cache before the database:
//
//   - The cache has it (a "hit"): answer with that copy. DynamoDB isn't asked
//   - The cache doesn't have it (a "miss"): get the product from the real
//     repository, save a copy in the cache
//
// This pattern is called "cache-aside": the code checks the cache itself, and
// fills it after a miss.
func (r *CachedProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	// Ask for the settings. Cache off: straight to DynamoDB, no copy read or kept.
	currentSettings := r.settings.Get(ctx, time.Now())

	if !currentSettings.CacheOn {
		return r.store.GetProduct(ctx, id)
	}

	start := time.Now()

	// Step 1: look in the cache. If a copy is there (a hit), answer with it.
	var product models.Product

	if r.readCopy(ctx, productKey(id), &product) {
		logRead(productKey(id), "hit", start)

		return product, true, nil
	}

	// Step 2: not in the cache (a miss), so ask DynamoDB.
	product, ok, err := r.store.GetProduct(ctx, id)

	logRead(productKey(id), "miss", start)

	if err != nil {
		return models.Product{}, false, err
	}

	// A product that doesn't exist isn't kept: there's nothing to copy.
	if !ok {
		return models.Product{}, false, nil
	}

	// Step 3: save a copy in the cache for next time, for as long as the
	// settings say (an hour by default), then answer. If saving fails, the
	// answer is still right, so the request doesn't fail.
	r.keepCopy(ctx, productKey(id), product, currentSettings.ProductTTL)

	return product, true, nil
}

// ---------------------------------------------------------------------

// readCopy looks key up in the cache and, on a hit, turns the JSON copy back
// into value. It returns true on a hit, false on a miss. If the cache fails,
// or the copy can't be read, it logs a WARN and returns false - a miss - so
// the caller simply asks the real repository instead.
func (r *CachedProductRepository) readCopy(ctx context.Context, key string, value any) bool {
	cached, found, err := r.cache.Get(ctx, key)

	if err != nil {
		slog.Warn("cache read failed, using the database instead", "key", key, "err", err)

		return false
	}

	if !found {
		return false
	}

	err = json.Unmarshal([]byte(cached), value)

	if err != nil {
		slog.Warn("cached copy can't be read, using the database instead", "key", key, "err", err)

		return false
	}

	return true
}

// ---------------------------------------------------------------------

// keepCopy saves value in the cache, as JSON, for ttl. It never fails the
// request: if saving doesn't work, it logs a WARN and the next read is simply
// a miss again.
func (r *CachedProductRepository) keepCopy(ctx context.Context, key string, value any, ttl time.Duration) {
	asJSON, err := json.Marshal(value)

	if err != nil {
		slog.Warn("can't prepare a copy for the cache", "key", key, "err", err)

		return
	}

	err = r.cache.Set(ctx, key, string(asJSON), ttl)

	if err != nil {
		slog.Warn("cache save failed", "key", key, "err", err)
	}
}

// ---------------------------------------------------------------------

// logRead writes one INFO line per read: which key, "hit" or "miss", and how
// many milliseconds it took to find the answer. A miss followed by a hit on the
// same key shows what the cache saves, e.g.
//
//	{"level":"INFO","msg":"cache read","key":"product:prod_001","result":"miss","ms":18.4}
//	{"level":"INFO","msg":"cache read","key":"product:prod_001","result":"hit","ms":1.2}
func logRead(key, result string, start time.Time) {
	ms := float64(time.Since(start).Microseconds()) / 1000

	slog.Info("cache read", "key", key, "result", result, "ms", ms)
}

// ---------------------------------------------------------------------

// listTTL is how long a copy of a list is kept: 30 minutes, as in the course.
// Shorter than a product's hour, because a list changes whenever any of its
// products does.
const listTTL = 30 * time.Minute

// allProductsKey is the name the full list is saved under in the cache.
const allProductsKey = "products:all"

// categoryKey gives the name one category's list is saved under, e.g.
// "products:category:Electronics" - one key per category, so each list is
// kept on its own.
func categoryKey(category string) string {
	return "products:category:" + category
}

// ---------------------------------------------------------------------

// GetAllProducts is GetProduct's cache-aside, for the full list.
func (r *CachedProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	// Ask for the settings. Cache off: straight to DynamoDB, no copy read or kept.
	currentSettings := r.settings.Get(ctx, time.Now())

	if !currentSettings.CacheOn {
		return r.store.GetAllProducts(ctx)
	}

	start := time.Now()

	// Step 1: look in the cache. If a copy is there (a hit), answer with it.
	var products []models.Product

	if r.readCopy(ctx, allProductsKey, &products) {
		logRead(allProductsKey, "hit", start)

		return products, nil
	}

	// Step 2: not in the cache (a miss), so ask DynamoDB.
	products, err := r.store.GetAllProducts(ctx)

	logRead(allProductsKey, "miss", start)

	if err != nil {
		return nil, err
	}

	// Step 3: save a copy in the cache for next time, then answer.
	r.keepCopy(ctx, allProductsKey, products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// GetProductsByCategory is the same, for one category's list.
func (r *CachedProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	// Ask for the settings. Cache off: straight to DynamoDB, no copy read or kept.
	currentSettings := r.settings.Get(ctx, time.Now())

	if !currentSettings.CacheOn {
		return r.store.GetProductsByCategory(ctx, category)
	}

	start := time.Now()

	// Step 1: look in the cache. If a copy is there (a hit), answer with it.
	var products []models.Product

	if r.readCopy(ctx, categoryKey(category), &products) {
		logRead(categoryKey(category), "hit", start)

		return products, nil
	}

	// Step 2: not in the cache (a miss), so ask DynamoDB.
	products, err := r.store.GetProductsByCategory(ctx, category)

	logRead(categoryKey(category), "miss", start)

	if err != nil {
		return nil, err
	}

	// Step 3: save a copy in the cache for next time, then answer.
	r.keepCopy(ctx, categoryKey(category), products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// listKeys gives the names of every cached list: the full list, and one per
// category. A write deletes them all, since it can change any of them.
func listKeys() []string {
	keys := []string{allProductsKey}

	for _, category := range models.Categories() {
		keys = append(keys, categoryKey(category))
	}

	return keys
}

// ---------------------------------------------------------------------

// forget deletes copies that a write has made out of date, so the next read is
// a miss and fetches the fresh data. A failed delete never fails the write: the
// change is already saved, so it logs a WARN, and the old copy goes by itself
// when its TTL runs out.
func (r *CachedProductRepository) forget(ctx context.Context, keys []string) {
	err := r.cache.Delete(ctx, keys...)

	if err != nil {
		slog.Warn("cache delete failed, old copies stay until their TTL runs out", "keys", keys, "err", err)
	}
}

// ---------------------------------------------------------------------

// InsertProduct saves a new product in the real repository, then deletes the
// lists kept in the cache.
//
// Why: the cache may still hold the lists from before, e.g. "products:all"
// with 3 products. The new product makes that the 4th, but the cached list
// doesn't know - it would keep answering with only 3. Deleting the cached
// lists means the next read can't find them, so it asks the real repository
// and gets the new list, with all 4.
//
// Only the lists: a brand-new product has no copy of its own in the cache yet.
func (r *CachedProductRepository) InsertProduct(ctx context.Context, product models.Product) error {

	// Step 1: the real write. If it fails, nothing changed, so the copies stay.
	err := r.store.InsertProduct(ctx, product)

	if err != nil {
		return err
	}

	// Step 2: forget every list.
	r.forget(ctx, listKeys())

	return nil
}

// ---------------------------------------------------------------------

// UpdateProduct changes a product in the real repository, then deletes its copy
// and every list from the cache.
//
// Why: after a PUT from 199.99 to 179.99, the cached copy still says 199.99.
// Once it's deleted, the next read asks the real repository and gets 179.99.
// Every list goes too, since they hold the old price as well - and a PUT can
// move a product to another category, changing two lists at once.
func (r *CachedProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {

	// Step 1: the real write. If it fails (a 409, say), nothing changed, so the
	// copies stay.
	updated, err := r.store.UpdateProduct(ctx, product)

	if err != nil {
		return models.Product{}, err
	}

	// Step 2: forget the product's copy and every list.
	keys := listKeys()
	keys = append(keys, productKey(product.ID))

	r.forget(ctx, keys)

	return updated, nil
}

// ---------------------------------------------------------------------

// SetImage saves a new photo on a product, then forgets its copy and every
// list - the same as UpdateProduct, since the product changed.
func (r *CachedProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {

	// Step 1: the real write. If it fails, nothing changed, so the copies stay.
	err := r.store.SetImage(ctx, id, key, size, uploadedAt)

	if err != nil {
		return err
	}

	// Step 2: forget the product's copy and every list.
	keys := listKeys()
	keys = append(keys, productKey(id))

	r.forget(ctx, keys)

	return nil
}
