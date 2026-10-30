package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/db"
	"06-online_store_product_catalog_api/internal/settings"
	"context"
	"log/slog"
)

// NewStore creates the product repository used by a Lambda.
// Without a cache endpoint, or if the cache connection fails, it uses DynamoDB only.
// When the cache is connected, CacheOn controls whether reads use it.
func NewStore(ctx context.Context, tableName, cacheEndpoint, configPath string) (Store, error) {
	// Step 1: create the DynamoDB client and product repository.
	client, err := db.NewClient(ctx)

	if err != nil {
		return nil, err
	}

	store := NewProductRepository(client, tableName)

	// Step 2: without a cache endpoint, return the DynamoDB repository directly.
	if cacheEndpoint == "" {
		return store, nil
	}

	// Step 3: connect to Valkey. true enables TLS (an encrypted connection).
	// If the connection fails, log a warning and use DynamoDB only.
	valkey, err := cache.NewValkeyCache(cacheEndpoint, true)

	if err != nil {
		slog.Warn("cache unreachable at startup, running without it", "endpoint", cacheEndpoint, "err", err)

		return store, nil
	}

	// Step 4: start with default cache settings.
	// With a parameter path, load CacheOn and ProductTTL on the first settings request.
	cachedSettings := settings.NewFixedSettings(settings.Defaults)

	if configPath != "" {
		ssmClient, err := settings.NewClient(ctx)

		if err != nil {
			return nil, err
		}

		cachedSettings = settings.NewCachedSettings(settings.ParameterStore{Client: ssmClient}, configPath)
	}

	// Step 5: add the cache and settings to the product repository, then return it.
	return NewCachedProductRepository(store, valkey, cachedSettings), nil
}
