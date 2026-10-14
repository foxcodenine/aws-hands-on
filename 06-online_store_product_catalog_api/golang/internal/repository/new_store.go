package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/db"
	"06-online_store_product_catalog_api/internal/settings"
	"context"
	"log/slog"
)

// NewStore builds the products store a Lambda uses: the DynamoDB repository,
// with the cache in front of it when there is one. Every Lambda that reads or
// writes products calls it once, when it starts.
//
//   - cacheEndpoint empty (no CACHE_ENDPOINT on the Lambda): just the DynamoDB
//     repository, exactly as before the cache existed.
//   - cacheEndpoint set: connect to Valkey, and put CachedProductRepository in
//     front of DynamoDB. TLS is always on here, because in AWS the cache is
//     ElastiCache, which only accepts encrypted connections.
//
// If the cache can't be reached when the Lambda starts, it logs a WARN and
// carries on without it: the cache must never be what stops the API from
// working.
func NewStore(ctx context.Context, tableName, cacheEndpoint string) (Store, error) {

	// Step 1: the DynamoDB repository, which every Lambda needs.
	client, err := db.NewClient(ctx)

	if err != nil {
		return nil, err
	}

	store := NewProductRepository(client, tableName)

	// Step 2: no cache configured - use DynamoDB directly.
	if cacheEndpoint == "" {
		return store, nil
	}

	// Step 3: connect to the cache. If that fails, carry on without it.
	valkey, err := cache.NewValkeyCache(cacheEndpoint, true)

	if err != nil {
		slog.Warn("cache unreachable at startup, running without it", "endpoint", cacheEndpoint, "err", err)

		return store, nil
	}

	// Step 4: the cache in front of DynamoDB. For now the settings are fixed
	// at the defaults (cache on, products kept an hour); they aren't read
	// from Parameter Store yet.
	return NewCachedProductRepository(store, valkey, settings.Always(settings.Defaults)), nil
}
