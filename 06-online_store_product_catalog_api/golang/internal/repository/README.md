# repository

I use this package to read and save catalog products. The Lambda handlers call its methods without managing DynamoDB requests or cached copies themselves.

## Files

- [product_repo.go](./product_repo.go) — `ProductRepository`: reads and writes products in DynamoDB.
- [memory_product_repo.go](./memory_product_repo.go) — `MemoryProductRepository`: starts with three sample products in memory for unit tests, without AWS.
- [cached_product_repo.go](./cached_product_repo.go) — defines the `Store` interface and `CachedProductRepository`, which adds caching around another repository.
- [new_store.go](./new_store.go) — `NewStore`: prepares the repository and optional Valkey cache for a Lambda.

## How it works

`NewStore` uses DynamoDB alone when no cache endpoint is supplied or the cache connection fails.

When a cache is available:

- Each read checks the current settings. With caching off, it goes directly to the product store, without reading or saving cached copies.
- With caching on, a missing or unreadable cached copy falls back to DynamoDB, then the repository tries to cache the result as JSON.
- Successful inserts try to delete cached lists. Updates and photo changes also try to delete the individual product copy. These deletes still happen when caching is off.
- Cache errors are logged, not returned as failures of an otherwise successful product operation. Failed deletes can leave old copies until their TTL expires.

Individual product copies use `ProductTTL` from the settings. Lists use a fixed 30-minute TTL.

## Settings

`NewCachedProductRepository` takes the product store, cache and a `CacheSettings` value. That interface requires one method: `Current(ctx, now) settings.Settings`.

- A plain `settings.Settings` value returns its values. Unit tests can pass their own cache switch and TTL without AWS.
- A `*settings.Refresher` can return remembered values or load Parameter Store when a refresh is due.

`NewStore` currently passes `settings.Defaults()`: cache enabled and product TTL of one hour. Passing a refresher through Lambda startup is step 3b, still pending in [the plan](../../../docs/plan.md).

## Product rules

Duplicate IDs are rejected. Updates require a matching version and increase it by one. Photo changes leave the version unchanged.

Product lookups use the table's `id` key. Category queries use the `category-index` global secondary index. List reads do not handle pagination yet.

## Tests

The three unit test files use in-memory stores/caches or fixed SDK replies, without AWS calls. From 06's `golang/` directory:

```bash
go test -tags unit ./internal/repository
```

The two integration test files use DynamoDB Local and Valkey in GitHub Actions. The workflow runs them with `go test -tags integration ./...`.
