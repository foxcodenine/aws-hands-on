# settings

Defines two cache settings, with Parameter Store loading and five-minute reuse. Shared Lambda startup passes defaults or a refresher to the repository according to `CONFIG_PATH`. AWS configuration and deployment checks remain pending.

## Files

- [settings.go](./settings.go) — `Settings`, the default values and `Current` for a plain settings value.
- [parameter_store.go](./parameter_store.go) — prepares the AWS client and loads both settings from Parameter Store.
- [refresh.go](./refresh.go) — `Refresher`, which reuses settings for five minutes and keeps previous values if a load fails.

## Values

| Field | Purpose | Default |
|---|---|---|
| `CacheEnabled` | Whether product reads should check Valkey | `true` |
| `ProductTTL` | How long a product copy should stay cached | One hour |

[settings.go](./settings.go) defines these values. `Defaults()` returns a new `Settings` value containing the defaults.

`Settings.Current(ctx, now)` returns those values directly. It matches the method on `Refresher`, so the repository can use either one. Its context and time arguments are present to match that shared method; a plain value does not need them.

## Loading from AWS

[parameter_store.go](./parameter_store.go) has two functions:

1. `NewClient(ctx)` prepares the AWS client using the Region and credentials. It does not read parameters.
2. `Load(ctx, client, path)` uses that client to fetch both parameters and return a `Settings` value.

For the path `/hands-on/06/dev`, the requested names are:

- `/hands-on/06/dev/cache/enabled`
- `/hands-on/06/dev/cache/product-ttl-seconds`

Parameter Store holds text. For example, `"false"` and `"600"` become:

```go
Settings{
    CacheEnabled: false,
    ProductTTL:   10 * time.Minute,
}
```

Missing, empty or invalid values keep the default for that field. Numeric TTLs are limited to 60–86400 seconds before conversion to a duration. If the AWS request fails, `Load` returns defaults and the error.

Each `Load` call makes an AWS request. Use the refresher below to keep the values between requests.

## Keeping settings between requests

[refresh.go](./refresh.go) adds `Refresher`. `NewStore` creates one at Lambda startup when a parameter path is set. The repository calls `Current` during reads, one call at a time:

```go
refresher := NewRefresher(client, path)
values := refresher.Current(ctx, time.Now())
```

- `NewRefresher` starts with defaults. It does not read AWS.
- The first `Current` call uses `Load` to read the settings.
- Calls within five minutes return the remembered values.
- Once five minutes have passed, the next call tries another load. There is no background timer.
- Each load has a one-second timeout, or the caller's earlier deadline.
- A failed load logs a WARN and keeps the previous values, or defaults if no load has succeeded. The next attempt waits another five minutes.

`now` is a plain time value. App code supplies `time.Now()`; tests can supply a time six minutes later without waiting.

These settings stay in the Lambda environment's memory. Valkey separately holds cached products.

## Use in the repository

`CachedProductRepository` asks for `Current` at the start of each read. It skips the cache when `CacheEnabled` is false and uses `ProductTTL` when saving a product copy. Lists keep a 30-minute lifetime, and writes invalidate old copies even when caching is off.

The repository's `CacheSettings` interface accepts a plain `Settings` value or a `*Refresher`. When Valkey is connected, `NewStore` selects one at startup:

- Empty `CONFIG_PATH`: pass `Defaults()`, without creating a Parameter Store client.
- Set `CONFIG_PATH`: prepare the client and refresher, then pass the refresher to the repository.

The entrypoints pass the path through shared setup. Startup and write operations do not fetch parameter values; product reads trigger loading. Terraform defines the path, parameters and permissions. The parameter prefix was corrected to `/hands-on/06/<stage>` after an AWS reserved-name error. The user confirmed applying the corrected configuration and private endpoint without errors. Runtime setting-change checks remain pending.

## Tests

Tests supply fixed HTTP replies to the SDK, without contacting AWS:

- [parameter_store_test.go](./parameter_store_test.go) checks names, conversion, defaults, TTL limits and AWS failures.
- [refresh_test.go](./refresh_test.go) checks reuse, refresh timing, failed loads, warnings and timeouts.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/settings
```
