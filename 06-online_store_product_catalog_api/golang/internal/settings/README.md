# settings

This package loads cache settings from AWS Parameter Store and keeps a local copy in each Lambda execution environment.

## Settings

- `CacheOn` — whether product reads check the cache before DynamoDB. Default: `true`.
- `ProductTTL` — how long a product copy stays cached. Default: one hour.

The parameter names are `CONFIG_PATH` plus `/cache/enabled` or `/cache/product-ttl-seconds`. For dev, `CONFIG_PATH` is `/aws-hands-on/06/dev`.

Parameter Store holds text. This package converts it into Go values. Missing or unreadable values use defaults; TTL numbers outside one minute to 24 hours use the nearest limit.

## Files

- [settings.go](./settings.go) — the two values, their defaults and text-conversion helpers.
- [parameter_store.go](./parameter_store.go) — `ParameterStore.Load` fetches both parameters in one AWS call and converts them into `Settings`.
- [cached_settings.go](./cached_settings.go) — `CachedSettings.Get` returns the saved settings, loading fresh ones when needed.

## Where it fits

`Settings` holds the two values. `CachedSettings` holds a `Settings` value and decides when to refresh it.

`repository.NewStore` prepares the settings. Product reads call `CachedSettings.Get`:

1. Return the saved values while they are fresh, or when using fixed settings.
2. On first use and after five minutes, call `ParameterStore.Load` with a one-second limit.
3. Save the new values if loading succeeds. Otherwise, keep the previous settings, or defaults on the first failure.

A failed load also waits five minutes before another attempt. This refresh happens during a product request; there is no background timer.

The `Loader` interface requires one method: `Load(ctx, path) (Settings, error)`. Production uses `ParameterStore`; refresh tests supply a plain struct containing settings and an error.

`NewFixedSettings(values)` creates settings that never refresh. It leaves the loader empty, so `Get` always returns the supplied values. `NewStore` uses this when `CONFIG_PATH` is empty, and repository tests use it to choose settings without AWS.

The Go loading code is present. The AWS parameters, permissions and private SSM endpoint remain pending in lesson 7.

## Tests

- [settings_test.go](./settings_test.go) checks text conversion, defaults and TTL limits.
- [parameter_store_test.go](./parameter_store_test.go) gives the SDK fixed HTTP replies to check requested names, returned values, missing parameters and AWS errors.
- [cached_settings_test.go](./cached_settings_test.go) uses a plain settings loader to check reuse, refresh timing, failures and fixed settings.

These are unit tests and make no AWS calls.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/settings
```
