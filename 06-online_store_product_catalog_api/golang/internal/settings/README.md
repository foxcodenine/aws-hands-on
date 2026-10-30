# settings

Loads two cache settings from AWS Parameter Store and reuses them for five minutes. Connecting the package to the repository and Lambda entrypoints is still pending.

## Values

| Field | Purpose | Default |
|---|---|---|
| `CacheEnabled` | Whether product reads should check Valkey | `true` |
| `ProductTTL` | How long a product copy should stay cached | One hour |

[settings.go](./settings.go) defines these values. `Defaults()` returns a new `Settings` value containing the defaults.

## Loading from AWS

[parameter_store.go](./parameter_store.go) has two functions:

1. `NewClient(ctx)` prepares the AWS client using the Region and credentials. It does not read parameters.
2. `Load(ctx, client, path)` uses that client to fetch both parameters and return a `Settings` value.

For the path `/aws-hands-on/06/dev`, the requested names are:

- `/aws-hands-on/06/dev/cache/enabled`
- `/aws-hands-on/06/dev/cache/product-ttl-seconds`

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

[refresh.go](./refresh.go) adds `Refresher`. Create one at Lambda startup, then use it from the handler, one call at a time:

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

These settings stay in the Lambda environment's memory. Valkey separately holds cached products. The current repository and Lambda entrypoints do not call this package yet.

## Tests

Tests supply fixed HTTP replies to the SDK, without contacting AWS:

- [parameter_store_test.go](./parameter_store_test.go) checks names, conversion, defaults, TTL limits and AWS failures.
- [refresh_test.go](./refresh_test.go) checks reuse, refresh timing, failed loads, warnings and timeouts.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/settings
```
