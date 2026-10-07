package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"context"
	"encoding/json"
	"log/slog"
	"time"
)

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
// reads are cached; the writes still pass straight through to the real one.
type CachedProductRepository struct {
	store Store       // the real repository: DynamoDB, or the in-memory one in tests
	cache cache.Cache // where the copies are kept
}

// ---------------------------------------------------------------------

func NewCachedProductRepository(store Store, c cache.Cache) *CachedProductRepository {
	return &CachedProductRepository{store: store, cache: c}
}

// ---------------------------------------------------------------------

// productTTL is how long a copy of one product is kept: an hour, as in the
// course.
const productTTL = time.Hour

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

	// Step 1: a copy in the cache is the answer.
	var product models.Product

	if r.readCopy(ctx, productKey(id), &product) {
		return product, true, nil
	}

	// Step 2: a miss - ask the real repository.
	product, ok, err := r.store.GetProduct(ctx, id)

	if err != nil {
		return models.Product{}, false, err
	}

	// A product that doesn't exist isn't kept: there's nothing to copy.
	if !ok {
		return models.Product{}, false, nil
	}

	// Step 3: keep a copy for next time, then answer. If keeping it fails, the
	// product is still the right answer, so the request doesn't fail.
	r.keepCopy(ctx, productKey(id), product, productTTL)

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

	// Step 1: a copy in the cache is the answer.
	var products []models.Product

	if r.readCopy(ctx, allProductsKey, &products) {
		return products, nil
	}

	// Step 2: a miss - ask the real repository.
	products, err := r.store.GetAllProducts(ctx)

	if err != nil {
		return nil, err
	}

	// Step 3: keep a copy for next time, then answer.
	r.keepCopy(ctx, allProductsKey, products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// GetProductsByCategory is the same, for one category's list.
func (r *CachedProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {

	// Step 1: a copy in the cache is the answer.
	var products []models.Product

	if r.readCopy(ctx, categoryKey(category), &products) {
		return products, nil
	}

	// Step 2: a miss - ask the real repository.
	products, err := r.store.GetProductsByCategory(ctx, category)

	if err != nil {
		return nil, err
	}

	// Step 3: keep a copy for next time, then answer.
	r.keepCopy(ctx, categoryKey(category), products, listTTL)

	return products, nil
}

// ---------------------------------------------------------------------

// InsertProduct passes through to the real repository.
func (r *CachedProductRepository) InsertProduct(ctx context.Context, product models.Product) error {
	return r.store.InsertProduct(ctx, product)
}

// ---------------------------------------------------------------------

// UpdateProduct passes through to the real repository.
func (r *CachedProductRepository) UpdateProduct(ctx context.Context, product models.Product) (models.Product, error) {
	return r.store.UpdateProduct(ctx, product)
}

// ---------------------------------------------------------------------

// SetImage passes through to the real repository.
func (r *CachedProductRepository) SetImage(ctx context.Context, id, key string, size int64, uploadedAt string) error {
	return r.store.SetImage(ctx, id, key, size, uploadedAt)
}
