# Lesson 7 — Runtime settings and implementation status

**Status: settings rebuild pending.** Reproducible builds remain complete. The previous settings package, its tests and its connections to the app were removed on 2026-10-30 after checkpoint commit `6fa708c`.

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
| Module 1: settings and cache integration | Removed; reopen steps 1–3b for the rebuild |
| Module 1: AWS configuration and deployed checks | Pending |
| Module 2: retries and deadlines | Planned; not implemented |

The endpoint is needed because the private subnets currently have no internet route. The DynamoDB gateway endpoint reaches DynamoDB; Parameter Store needs its own connection path.

## Next implementation step

Start with the two settings values and their defaults. Add one-time AWS loading, value validation and refresh behavior in separate small steps. Agree the new design before connecting it to the repository and entrypoints.

## References

- [Shared store setup](../../golang/internal/repository/new_store.go) and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [All lesson summaries](./index.md).
