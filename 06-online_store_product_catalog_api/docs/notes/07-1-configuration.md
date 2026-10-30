# Settings in Parameter Store

**Startup wiring rebuilt, 2026-10-30.** I saved the old implementation in checkpoint commit `6fa708c`, removed it, then rebuilt values, loading, five-minute reuse, the repository's settings input and Lambda startup wiring in small steps. My local build script check and AWS configuration are still pending.

## What the rebuild is for

Parameter Store will hold two text values. The Go code will convert them into a cache on/off switch and a product cache lifetime. These are configuration values, separate from the product data stored in Valkey.

| Parameter | Example text | Go value |
|---|---|---|
| `/aws-hands-on/06/dev/cache/enabled` | `"true"` | `CacheEnabled: true` |
| `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `"3600"` | `ProductTTL: time.Hour` |

## Settings behavior

- Load both parameters in one AWS request.
- Reuse settings for five minutes between load attempts, including failed attempts. Refresh during a product read, without a background timer.
- Limit each load to one second. Keep the previous settings on failure, or defaults if no load has succeeded.
- Use defaults for missing or invalid values: cache enabled and product TTL of one hour. Numeric TTLs outside one minute to 24 hours use the nearest limit.

The planned Parameter Store setup lets me change cache settings without deploying Lambda again. Each Lambda environment picks up changes on its own refresh schedule.

## Current progress

The replacement [settings package](../../golang/internal/settings/README.md) separates the values, AWS read and reuse:

- `Defaults()` supplies the default values.
- `NewClient(ctx)` prepares the AWS client.
- `Load(ctx, client, path)` reads both parameters once, with defaults and TTL limits.
- `NewRefresher(client, path)` prepares the remembered settings; `Current(ctx, now)` returns them or tries a load when five minutes have passed.
- A plain `Settings` value also provides `Current(ctx, now)`, returning its values. The repository accepts either form through its `CacheSettings` interface.

I pass `time.Now()` during normal use and later times in tests, so checking a refresh after six minutes does not require waiting. Separate timeout tests check that the SDK receives the one-second limit and respects an earlier caller deadline. All settings tests use HTTP replies without contacting AWS.

The repository now checks the supplied settings on every read. With caching off, it skips cache reads and saves. With caching on, product copies use `ProductTTL`; lists keep thirty minutes. Writes still delete old copies while caching is off, so enabling caching again cannot bring those copies back.

The seven entrypoints that use a repository read `CONFIG_PATH` and pass it to `NewStore`. When Valkey is connected, an empty path supplies `settings.Defaults()`; a set path prepares a client and refresher. The first product read loads settings, rather than startup. The write handlers only write and invalidate copies, so they do not fetch parameters.

Terraform does not set the path yet, so the current deployment configuration still uses defaults. I need to run `./build.sh` from `golang/` to finish step 3b's check. AWS parameters, permissions, `CONFIG_PATH` in Terraform, the private SSM endpoint and deployment checks remain pending in [lesson 7's plan](../plan.md).
