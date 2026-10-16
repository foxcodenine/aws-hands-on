package repository

import (
	"06-online_store_product_catalog_api/internal/cache"
	"06-online_store_product_catalog_api/internal/db"
	"06-online_store_product_catalog_api/internal/settings"
	"context"
	"log/slog"
)

// NewStore runs once, when a Lambda starts. It gives back what the Lambda
// uses to read and save products:
//
//   - no CACHE_ENDPOINT:           DynamoDB only
//   - CACHE_ENDPOINT set:          the cache first, then DynamoDB
//   - CACHE_ENDPOINT set, but the
//     cache can't be reached:      DynamoDB only, and a WARN in the logs
func NewStore(ctx context.Context, tableName, cacheEndpoint, configPath string) (Store, error) {

	// Step 1: connect to DynamoDB.
	client, err := db.NewClient(ctx)

	if err != nil {
		return nil, err
	}

	store := NewProductRepository(client, tableName)

	// Step 2: no cache? Give back DynamoDB only.
	if cacheEndpoint == "" {
		return store, nil
	}

	// Step 3: connect to the cache. true = encrypted, which ElastiCache needs.
	// Can't connect? Give back DynamoDB only.
	valkey, err := cache.NewValkeyCache(cacheEndpoint, true)

	if err != nil {
		slog.Warn("cache unreachable at startup, running without it", "endpoint", cacheEndpoint, "err", err)

		return store, nil
	}

	// Step 4: the settings. With a path, cache settings from Parameter Store;
	// without one, use the defaults.
	cachedSettings := settings.Always(settings.Defaults)

	if configPath != "" {
		ssmClient, err := settings.NewClient(ctx)

		if err != nil {
			return nil, err
		}

		cachedSettings = settings.NewCachedSettings(settings.ParameterStore{Client: ssmClient}, configPath)
	}

	// Step 5: the cache in front of DynamoDB.
	return NewCachedProductRepository(store, valkey, cachedSettings), nil
}
