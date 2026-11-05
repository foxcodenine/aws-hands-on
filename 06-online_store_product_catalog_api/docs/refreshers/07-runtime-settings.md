# Lesson 7 — Runtime settings and implementation status

**Status, 2026-11-05:** Go and startup checks are complete. The user confirmed a successful apply of the corrected parameter names, permissions, Lambda environment and private SSM endpoint. Steps 4a and 4b are checked. Runtime setting-change verification is next.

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

- The cached repository asks for `Current` at the start of each read.
- With `CacheEnabled` false, reads go straight to DynamoDB. With it true, reads check Valkey first.
- Product copies use `ProductTTL`; lists use thirty minutes.
- Successful writes invalidate affected cached copies, including when caching is off.
- Seven Lambda entrypoints read `CONFIG_PATH` and pass it to `NewStore` with the context, table name and cache address. `options` needs no repository.
- With Valkey connected and an empty path, `NewStore` passes `settings.Defaults()`: cache enabled and a one-hour product TTL.
- With Valkey connected and a set path, `NewStore` prepares a client and `Refresher`. The first read loads settings; startup does not fetch values.
- Insert, update and photo-processing operations write and invalidate copies without fetching settings.
- Terraform defines `CONFIG_PATH`, the two parameters and scoped SSM access. The user confirmed deployment after correcting the reserved name prefix.

## Objective

The objective is to change the cache on/off setting and product TTL without deploying new Lambda code. The planned AWS configuration stores those settings as named text values in Systems Manager Parameter Store.

| Setting | Planned parameter | Default |
|---|---|---|
| Cache on/off | `/hands-on/06/dev/cache/enabled` | `true` |
| Product cache lifetime | `/hands-on/06/dev/cache/product-ttl-seconds` | `3600` seconds |

The settings code handles defaults for missing or invalid values and product TTL limits of one minute through twenty-four hours. Shared Go code remains in packages compiled into the binaries; no Lambda layer is planned for it.

## Implementation status

| Part | Current position |
|---|---|
| Step 0: reproducible builds | Complete; retained |
| Module 1, step 1: read settings once | Rebuilt and unit tested |
| Module 1, step 2: five-minute reuse | Built and unit tested |
| Module 1, step 3a: repository uses settings | Built and unit tested |
| Module 1, step 3b: Parameter Store startup wiring | Complete; user confirmed all eight builds on 2026-10-31 |
| Module 1, step 4a: parameters and permissions | Complete; user confirmed apply |
| Module 1, step 4b: private SSM endpoint | Complete; user confirmed apply |
| Module 1, step 5: runtime setting changes | Pending |
| Module 2: retries and deadlines | Planned; not implemented |

`vpc.tf` now defines a private SSM interface endpoint in both private subnets, an endpoint security group accepting HTTPS from the Lambda group, and private DNS. The VPC's DNS hostnames are enabled. This supplies the connection path to Parameter Store; the existing DynamoDB gateway endpoint serves DynamoDB separately. The user confirmed applying these network changes. Runtime access still needs verification.

## Next implementation step

Establish a baseline with repeated product reads, then complete step 5: change `/hands-on/06/dev/cache/enabled` to false and back to true, allowing about five minutes of requests for each refresh. Confirm cache log behavior and that Terraform preserves the edited value. Apply success alone does not verify these runtime changes.

## References

- [Session handover](../handover.md) — current code, rebuild history, validation and remaining checks for the next agent.
- [Shared store setup](../../golang/internal/repository/new_store.go) and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [All lesson summaries](./index.md).
