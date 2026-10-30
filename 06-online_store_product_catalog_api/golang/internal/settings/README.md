# settings

Loads two cache settings from AWS Parameter Store. This first rebuild step reads them once; refreshing and app wiring are still pending.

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

Each `Load` call makes an AWS request. Five-minute reuse and the one-second load limit will be added in a later step. The current repository and Lambda entrypoints do not call this package yet.

## Tests

[parameter_store_test.go](./parameter_store_test.go) supplies fixed HTTP replies to the SDK, without contacting AWS. It checks the requested names, conversion, defaults, TTL limits and AWS failures.

From 06's `golang/` directory:

```bash
go test -tags unit ./internal/settings
```
