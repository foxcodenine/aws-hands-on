//go:build integration

// Runs CachedProductRepository on the real things: a Valkey server for the
// cache, and DynamoDB Local behind it. go test ./... skips this file; only go
// test -tags integration ./... runs it, in the workflow, where both are running
// as service containers.
package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/models"
	"06-online_store_product_catalog_api/internal/settings"
	"os"
	"testing"
)

// ---------------------------------------------------------------------

// Walks through the whole cache-aside story, with the real Valkey and the real
// DynamoDB code: a miss, a hit, a change through the wrapper, and a fresh read.
func TestCachedRepositoryOnRealValkeyAndDynamoDB(t *testing.T) {
	// Arrange: a fresh DynamoDB Local table (newTestRepository, from the
	// repository's own integration tests), one product in it, and the wrapper
	// in front of it with a real Valkey.
	store, ctx := newTestRepository(t)

	product := models.Product{ID: "prod_cached_1", Title: "Original title", Category: "Electronics", Price: 19.99, Version: 1}

	err := store.InsertProduct(ctx, product)

	if err != nil {
		t.Fatalf("insert into DynamoDB Local: %v", err)
	}

	endpoint := os.Getenv("VALKEY_ENDPOINT")

	if endpoint == "" {
		endpoint = "localhost:6379"
	}

	valkey, err := cache.NewValkeyCache(endpoint, false)

	if err != nil {
		t.Fatalf("connect to valkey: %v", err)
	}

	// Start with no copy of this product in Valkey, whatever ran before.
	err = valkey.Delete(ctx, productKey(product.ID))

	if err != nil {
		t.Fatalf("clear the cache: %v", err)
	}

	repo := NewCachedProductRepository(store, valkey, settings.NewFixedSettings(settings.Defaults))

	// 1. A miss: the first read comes from DynamoDB, and leaves a copy in Valkey.
	first, found, err := repo.GetProduct(ctx, product.ID)

	if err != nil || !found {
		t.Fatalf("first read: found = %v, err = %v", found, err)
	}

	_, cached, err := valkey.Get(ctx, productKey(product.ID))

	if err != nil || !cached {
		t.Fatalf("after the first read, Valkey has no copy: cached = %v, err = %v", cached, err)
	}

	// 2. A hit: change the product in DynamoDB behind the cache's back. The
	// next read still gets the old title - it came from Valkey.
	behind := first
	behind.Title = "Changed behind the cache"

	_, err = store.UpdateProduct(ctx, behind)

	if err != nil {
		t.Fatalf("change DynamoDB directly: %v", err)
	}

	hit, _, err := repo.GetProduct(ctx, product.ID)

	if err != nil {
		t.Fatalf("second read: %v", err)
	}

	if hit.Title != "Original title" {
		t.Errorf("second read: Title = %q, want the cached %q", hit.Title, "Original title")
	}

	// 3. A change through the wrapper: it writes to DynamoDB, then deletes the
	// copy in Valkey. DynamoDB is at version 2 after step 2.
	through := first
	through.Title = "Changed through the wrapper"
	through.Version = 2

	_, err = repo.UpdateProduct(ctx, through)

	if err != nil {
		t.Fatalf("change through the wrapper: %v", err)
	}

	// 4. A fresh read: the copy is gone, so this one comes from DynamoDB again,
	// with the new title.
	fresh, _, err := repo.GetProduct(ctx, product.ID)

	if err != nil {
		t.Fatalf("fresh read: %v", err)
	}

	if fresh.Title != "Changed through the wrapper" {
		t.Errorf("fresh read: Title = %q, want %q - the copy in Valkey wasn't deleted", fresh.Title, "Changed through the wrapper")
	}
}
