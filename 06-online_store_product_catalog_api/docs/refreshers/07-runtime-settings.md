# Lesson 7 — Runtime settings and implementation status

**Status: loading and refresh code built.** Reproducible builds remain complete. The settings package loads the two parameters, reuses them for five minutes and limits each load attempt to one second. App wiring and AWS configuration remain pending.

## Reading the settings

- `Settings` holds `CacheEnabled` and `ProductTTL`.
- `Defaults()` returns cache enabled with a one-hour product TTL.
- `NewClient(ctx)` prepares the AWS client.
- `Load(ctx, client, path)` fetches both parameters once and returns their Go values. It handles defaults and TTL limits.

Each `Load` call makes an AWS request. Unit tests use fixed SDK replies, without AWS access.

## Five-minute reuse

- `NewRefresher(client, path)` remembers the client, path and default settings. It does not read AWS.
- `Current(ctx, now)` loads on its first call, then returns the remembered values for five minutes.
- After five minutes, the next call tries a refresh, with a one-second timeout or the caller's earlier deadline.
- A failed attempt logs a WARN and keeps the previous settings, or defaults if no load has succeeded. Another attempt waits five minutes.

There is no background timer. Each Lambda environment will have its own `Refresher`; Valkey separately holds the product copies.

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

The settings code handles defaults for missing or invalid values and product TTL limits of one minute through twenty-four hours. Shared Go code remains in packages compiled into the binaries; no Lambda layer is planned for it.

## Implementation status

| Part | Current position |
|---|---|
| Step 0: reproducible builds | Complete; retained |
| Module 1, step 1: read settings once | Rebuilt and unit tested |
| Module 1, step 2: five-minute reuse | Built and unit tested |
| Module 1, steps 3a–3b: app integration | Pending |
| Module 1: AWS configuration and deployed checks | Pending |
| Module 2: retries and deadlines | Planned; not implemented |

A private SSM VPC endpoint is planned because the private subnets currently have no internet route. The DynamoDB gateway endpoint reaches DynamoDB; Parameter Store needs its own connection path.

## Next implementation step

Review [refresh.go](../../golang/internal/settings/refresh.go), then proceed to **step 3a — Use the settings in the cache**. That step makes the repository follow `CacheEnabled` and `ProductTTL`; startup wiring follows in step 3b.

## References

- [Shared store setup](../../golang/internal/repository/new_store.go) and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [All lesson summaries](./index.md).
