# cache

I use this package to keep temporary copies of product data, so repeated reads do not always need DynamoDB.

## Files

- [cache.go](./cache.go) — the `Cache` interface: `Get`, `Set` and `Delete`.
- [memory.go](./memory.go) — `MemoryCache`, a Go map used in unit tests.
- [valkey.go](./valkey.go) — `ValkeyCache`, used with ElastiCache in Lambda and a Valkey container in CI.
- [valkey_integration_test.go](./valkey_integration_test.go) — checks saving, reading, expiry and deletion against Valkey.

## Where it fits

`repository.CachedProductRepository` decides what to cache and converts product data to and from JSON. This package only stores and retrieves strings.

- `Get` returns the value and whether it was found. Missing or expired keys are not errors.
- `Set` saves a value for a TTL (time to live).
- `Delete` removes keys when their cached copies are no longer needed.

If a cache read fails, the repository reads DynamoDB instead. Valkey allows 1 second to connect and 500 milliseconds per operation. Connections use TLS encryption in AWS, but not in the CI container.

## Tests

From 06's `golang/` directory, repository unit tests use `MemoryCache` without AWS or Valkey:

```bash
go test -tags unit ./internal/repository
```

The Valkey integration tests run in GitHub Actions with its service container. The workflow uses `go test -tags integration ./...` to run all integration tests.
