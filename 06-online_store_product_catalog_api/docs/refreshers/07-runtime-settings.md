# Lesson 7 — Runtime settings and implementation status

**Status: first loading step rebuilt.** Reproducible builds remain complete. After removing the old implementation, the replacement now defines the two settings and loads them once from Parameter Store. Refresh behavior, app wiring and AWS configuration remain pending.

## First rebuilt step

- `Settings` holds `CacheEnabled` and `ProductTTL`.
- `Defaults()` returns cache enabled with a one-hour product TTL.
- `NewClient(ctx)` prepares the AWS client.
- `Load(ctx, client, path)` fetches both parameters once and returns their Go values. It handles defaults and TTL limits.

Each `Load` call makes an AWS request. There is no five-minute reuse or fixed one-second load limit yet. Unit tests use fixed SDK replies, without AWS access.

## Current application

- The cached repository checks Valkey before DynamoDB.
- Product copies use a fixed one-hour TTL; lists use thirty minutes.
- Successful writes invalidate affected cached copies.
- `NewStore` accepts the context, table name and cache address. It prepares DynamoDB and optional Valkey caching.
- Lambda entrypoints no longer read `CONFIG_PATH`. The app does not load settings from Parameter Store.

## Objective

The objective is to change the cache on/off setting and product TTL without deploying new Lambda code. The planned AWS configuration stores those settings as named text values in Systems Manager Parameter Store.

| Setting | Planned parameter | Default |
|---|---|---|
| Cache on/off | `/aws-hands-on/06/dev/cache/enabled` | `true` |
| Product cache lifetime | `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `3600` seconds |

The planned behavior includes defaults for missing or invalid values, product TTL limits of one minute through twenty-four hours, five-minute reuse of settings, and a one-second limit on each load attempt. A failed refresh should keep the previous settings.

The settings copy will live in each Lambda execution environment. Valkey separately holds the cached product data. Shared Go code will remain in packages compiled into the binaries; no Lambda layer is planned for it.

## Implementation status

| Part | Current position |
|---|---|
| Step 0: reproducible builds | Complete; retained |
| Module 1, step 1: read settings once | Rebuilt and unit tested |
| Module 1, steps 2–3b: refresh and app integration | Pending |
| Module 1: AWS configuration and deployed checks | Pending |
| Module 2: retries and deadlines | Planned; not implemented |

A private SSM VPC endpoint is planned because the private subnets currently have no internet route. The DynamoDB gateway endpoint reaches DynamoDB; Parameter Store needs its own connection path.

## Next implementation step

Read [settings.go](../../golang/internal/settings/settings.go) first, then [parameter_store.go](../../golang/internal/settings/parameter_store.go). Review this one-time loading path before agreeing the refresh step or connecting it to the app.

## References

- [Shared store setup](../../golang/internal/repository/new_store.go) and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [All lesson summaries](./index.md).
