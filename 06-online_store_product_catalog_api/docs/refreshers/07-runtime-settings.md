# Lesson 7 — Runtime settings and resilience

**Status, 2026-11-10:** module 1's runtime checks are complete and its configuration notes are reviewed; its fuller README wrap-up remains to be reconciled. Module 2's steps through 5 are built and checked, including the live 503 and recovery HTTP 200/e2e pass. The normal two-second timeout is committed in `1ad90d8`. Step 6's README decision table and first-person resilience notes are written. Step 6 is complete with cleanup explicitly deferred on 2026-11-10 so the user can reuse the deployed stack for the next lesson.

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

The objective is to change the cache on/off setting and product TTL without deploying new Lambda code. The deployed configuration stores those settings as named text values in Systems Manager Parameter Store. The live step 5 check verified the cache switch; it did not separately test TTL expiry.

| Setting | Parameter | Default |
|---|---|---|
| Cache on/off | `/hands-on/06/dev/cache/enabled` | `true` |
| Product cache lifetime | `/hands-on/06/dev/cache/product-ttl-seconds` | `3600` seconds |

The settings code handles defaults for missing or invalid values and product TTL limits of one minute through twenty-four hours. Shared Go code remains in packages compiled into the binaries; no Lambda layer is used for it.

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
| Module 1, step 5: runtime setting changes | Complete; user confirmed on 2026-11-06 |
| Module 1, step 6: notes and cleanup | Notes reviewed; prior destroy confirmed, fuller README wrap-up still to reconcile |
| Module 2, step 1a: shared AWS configuration | Built and checked; committed in `3508397` |
| Module 2, step 1b: explicit retries | Built and checked; committed in `cf04c58` |
| Module 2, step 2: HTTP attempt timeout | Built and checked; committed in `d3f3860` |
| Module 2, steps 3a–3b: request deadlines | Helper and handler wiring built and checked; committed in `8171f10` and `060d921` |
| Module 2, step 4: timeout-to-503 mapping | Built and checked; committed in `f2abeae` |
| Module 2, step 5: deployed timeout test | Complete; live 503, restoration in `1ad90d8`, recovery HTTP 200 and e2e pass confirmed |
| Module 2, step 6: decisions and cleanup | Complete; decision table/notes written, cleanup explicitly deferred for continuation |

`vpc.tf` defines a private SSM interface endpoint in both private subnets, an endpoint security group accepting HTTPS from the Lambda group, and private DNS. The VPC's DNS hostnames are enabled. This supplies the connection path to Parameter Store; the existing DynamoDB gateway endpoint serves DynamoDB separately. The user confirmed applying these network changes and completing the runtime cache-switch check.

## Runtime verification

- Switching caching off stopped `cache read` log entries after settings refreshed.
- Restoring `true` through the CLI returned parameter version 8; `get-parameter` confirmed the value, and cache hits returned around 1.6–1.8 ms.
- The user confirmed HTTP 200 and product JSON for both cache settings, with screenshots.
- The settings-refresh warning query found no matching rows for `get_product` in the selected hour. It does not establish that every Lambda was exercised.
- Terraform preserved the manually edited value through `ignore_changes = [value]`. Unrelated Lambda ZIP and API deployment differences remain unexplained; no apply was needed for the setting test.

The [Logs Insights notes](../logs-insights.md) explain both queries line by line. Module 1's manual checks did not establish a full integration/e2e suite pass. Module 2's trial later ran e2e tests and failed with the expected 503s; the user then confirmed green recovery e2e results on 2026-11-10.

## Module 2 — Retries, time limits and errors

`internal/awsconfig.Load(ctx)` prepares the SDK configuration used by DynamoDB, S3 and Parameter Store. Each client gets its own standard retryer and retry quota, with three total attempts and waits capped at one second. The normal HTTP timeout is two seconds per attempt. Parameter Store's existing one-second overall read context can end its work sooner.

Each product and photo handler calls `requestContext(ctx)` once and defers cancel. Calls share a deadline one second before Lambda's deadline, leaving time to return a result. `ProcessImage` uses one context for the whole event. Contexts without deadlines stay unchanged; `options` needs no dependency calls. Lambda's configured ten-second timeout itself is unchanged.

The DynamoDB repository uses `isTemporary` in all six methods. It recognizes throttling, wrapped context deadlines, HTTP/network timeouts and AWS timeout codes, mapping them to `ErrUnavailable`. API handlers return 503 with `service_unavailable`, the existing try-again-later message and the request ID. Other unexpected errors stay 500. Cache/settings fallback and asynchronous image-processing errors keep their existing behavior. No circuit breaker or separate retry loop was added.

Unit tests check configuration, deadline behavior, context propagation and error mapping. On 2026-11-08, the live one-millisecond trial returned HTTP 503 for a fresh product ID, with request ID `cd48b0c5-e8f8-44e0-a7a2-b71c775fd73a`. After restoring two seconds, the user supplied HTTP 200 and expected `prod_001` JSON on 2026-11-10 at 18:43 UTC, then confirmed the recovery workflow's e2e tests passed. Step 5 is complete.

## Next step

Explain and agree lesson 8's proposed queue steps. The [README table](../../README.md#resilience-decisions) and [resilience notes](../notes/07-2-resilience.md) are written and cover all five required services/flows. Module 2 step 6 is checked; the user chose to defer cleanup and reuse the stack. Do not require destroy before continuing. The current API and detailed evidence are in [handover.md](../handover.md).

The stack is deployed with recovery checks complete and documentation written. Cleanup is intentionally deferred for the next lesson. The previous long destroy completed; it is not an active blocker. Any future Terraform dependency hardening needs a separate explanation and authorization.

## References

- [Session handover](../handover.md) — current code, rebuild history, validation and remaining checks for the next agent.
- [Shared store setup](../../golang/internal/repository/new_store.go) and [get_product entrypoint](../../golang/cmd/get_product/main.go).
- [AWS configuration](../../golang/internal/awsconfig/awsconfig.go), [request context](../../golang/internal/api/request_context.go) and [temporary-error classification](../../golang/internal/repository/product_repo.go).
- [Settings package overview](../../golang/internal/settings/README.md).
- [Configuration notes](../notes/07-1-configuration.md), [build script](../../golang/build.sh), and [full build plan](../plan.md).
- [Resilience notes](../notes/07-2-resilience.md) and the [README decision table](../../README.md#resilience-decisions).
- [All lesson summaries](./index.md).
