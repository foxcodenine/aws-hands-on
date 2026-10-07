package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"context"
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
// methods, so the handlers can use it without knowing it's there. For now
// every method just passes through to the real one; the caching comes next.
type CachedProductRepository struct {
	store Store       // the real repository: DynamoDB, or the in-memory one in tests
	cache cache.Cache // where the copies are kept
}

// ---------------------------------------------------------------------

func NewCachedProductRepository(store Store, c cache.Cache) *CachedProductRepository {
	return &CachedProductRepository{store: store, cache: c}
}

// ---------------------------------------------------------------------

// GetProduct passes through to the real repository.
func (r *CachedProductRepository) GetProduct(ctx context.Context, id string) (models.Product, bool, error) {
	return r.store.GetProduct(ctx, id)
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
