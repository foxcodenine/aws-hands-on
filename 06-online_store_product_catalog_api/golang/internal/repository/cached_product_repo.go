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
// methods, so the handlers can use it without knowing it's there. GetProduct
// is cached; the other methods still pass straight through to the real one.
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

	// Step 1: look in the cache. If the cache itself fails, carry on as if it
	// were a miss: the cache only holds copies, and the real repository still
	// has everything.
	cached, found, err := r.cache.Get(ctx, productKey(id))

	if err != nil {
		slog.Warn("cache read failed, using the database instead", "key", productKey(id), "err", err)
		found = false
	}

	// Step 2: a hit - turn the JSON copy back into a product. A copy that
	// can't be read counts as a miss too.
	if found {
		var product models.Product

		err = json.Unmarshal([]byte(cached), &product)

		if err == nil {
			return product, true, nil
		}

		slog.Warn("cached copy can't be read, using the database instead", "key", productKey(id), "err", err)
	}

	// Step 3: a miss - ask the real repository.
	product, ok, err := r.store.GetProduct(ctx, id)

	if err != nil {
		return models.Product{}, false, err
	}

	// A product that doesn't exist isn't kept: there's nothing to copy.
	if !ok {
		return models.Product{}, false, nil
	}

	// Step 4: keep a copy for next time, then answer. If keeping it fails, the
	// product is still the right answer, so the request doesn't fail.
	r.keepCopy(ctx, productKey(id), product, productTTL)

	return product, true, nil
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

// GetAllProducts passes through to the real repository.
func (r *CachedProductRepository) GetAllProducts(ctx context.Context) ([]models.Product, error) {
	return r.store.GetAllProducts(ctx)
}

// ---------------------------------------------------------------------

// GetProductsByCategory passes through to the real repository.
func (r *CachedProductRepository) GetProductsByCategory(ctx context.Context, category string) ([]models.Product, error) {
	return r.store.GetProductsByCategory(ctx, category)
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
