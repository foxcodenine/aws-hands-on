# Settings in Parameter Store

## How the settings reach the cache

I keep the two values in `Settings`: `CacheOn` and `ProductTTL`. `CachedSettings` holds a copy of these values in each Lambda execution environment.

```text
Product repository
  → CachedSettings.Get(ctx, now)       return the saved settings
    → ParameterStore.Load(ctx, path)  only when a refresh is needed
      → AWS GetParameters             fetch both text values in one call
```

`ParameterStore.Load` converts the returned text directly into `Settings`. The refresh code receives Go values such as `CacheOn: true` and `ProductTTL: time.Hour`.

| Parameter | Example text | Go value |
|---|---|---|
| `/aws-hands-on/06/dev/cache/enabled` | `"true"` | `CacheOn: true` |
| `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `"3600"` | `ProductTTL: time.Hour` |

## Refreshing and failures

- Settings load on the first product read, then the next read after five minutes tries a refresh.
- Each load has a one-second limit. If it fails, the previous settings are kept, or defaults on the first failure.
- `lastReadAttempt` records successful and failed attempts, so a failure does not trigger another AWS call on every product request.
- Missing or invalid values use defaults. Numeric TTLs outside one minute to 24 hours use the nearest limit.

The planned Parameter Store setup lets me change cache settings without deploying Lambda again. Each Lambda environment picks up changes on its own refresh schedule.

## Fixed settings

`NewFixedSettings(values)` keeps the supplied values permanently. Its loader is empty, so `Get` returns those values without reading AWS. I use this for tests and when `CONFIG_PATH` is unset.

The `Loader` interface returns `Settings` and an error. Refresh tests can use a plain struct with these fields and simulate time passing, without AWS or parameter-name maps.

## Current progress

The Go code is in place. Creating the AWS parameters, granting access, adding the private SSM endpoint and checking changes against the deployed API remain pending in [lesson 7's plan](../plan.md).
