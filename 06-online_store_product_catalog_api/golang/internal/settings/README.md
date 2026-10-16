# settings

I use this package to read cache settings from AWS Parameter Store and keep a local copy in each Lambda.

## Settings

- `CacheOn` — whether product reads check the cache before DynamoDB. Default: `true`.
- `ProductTTL` — how long a product copy stays cached. Default: one hour.

The parameter names are `CONFIG_PATH` plus `/cache/enabled` or `/cache/product-ttl-seconds`. For dev, `CONFIG_PATH` is `/aws-hands-on/06/dev`.

Parameter Store holds text. This package converts it into Go values. Missing or unreadable values use defaults; TTL numbers outside one minute to 24 hours use the nearest limit.

## Files

- [settings.go](./settings.go) — defines the settings and defaults, reads both values, and checks them. The TTL is read as seconds.
- [parameter_store.go](./parameter_store.go) — creates the AWS client and retrieves parameter values.
- [cached_settings.go](./cached_settings.go) — remembers settings and decides when to refresh them.

## Where it fits

`repository.NewStore` creates `CachedSettings`. The cached repository calls its `Get` method when reading products.

The first call reads Parameter Store. Settings are then reused for five minutes; the next call after that tries to refresh them. Each read has a one-second limit. If it fails, the previous settings are kept (defaults on the first failure), and another attempt waits five minutes.

`Always` provides fixed settings without AWS calls, for tests or when `CONFIG_PATH` is unset.

## Tests

[settings_test.go](./settings_test.go) checks values and defaults. [cached_settings_test.go](./cached_settings_test.go) checks reuse, refresh, failures and fixed settings. Both use fake readers, not AWS.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/settings
```
