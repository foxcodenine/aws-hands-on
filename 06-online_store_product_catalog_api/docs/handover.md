# 06 — Session handover

Updated 2026-11-05. Read the root [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for the checks. This file records the stopping point and the context needed to resume.

## Resume here

Go settings code and startup checks through step 3b are complete. The latest apply failed creating both SSM parameters: `AccessDeniedException: No access to reserved parameter name`. The previous parameter prefix began with `aws`, which AWS reserves along with `ssm` (case insensitive). The earlier report of a fresh plan/apply did not confirm successful deployment. Step 4a is reopened; step 4b also remains unchecked.

**Current fix:** `terraform/parameters.tf` now sets `local.config_path = "/hands-on/06/${var.stage}"`. Both parameter names, the Lambda `CONFIG_PATH`, and IAM resource ARNs follow this shared value through existing references. Go code does not hardcode the path and needs no changes. Documentation examples and CLI commands use `/hands-on/06/dev`.

Step 4b code is also present in [terraform/vpc.tf](../terraform/vpc.tf): VPC DNS hostnames, the shared endpoint security group, TCP 443 ingress from the Lambda group, and the SSM interface endpoint in both private subnets with private DNS. Deployment of those resources is unconfirmed.

The next action is to validate and plan the corrected configuration, then retry deployment through the user's normal workflow. A failed apply can leave some resources created. Use the current Terraform state; do not require a destroy or assume the next plan must be three additions and one update. No resource-level plan or live AWS inspection has been performed by the assistant.

Before these edits, HEAD was `a826765`, after step 4a's code in `e7868bd`. Parameters are already tracked; the earlier handover's untracked descriptions are obsolete. Current edits include the path correction, the endpoint and progress documentation. Check Git again when resuming. If using Actions, the user must commit/push the correction and start a new workflow run on the updated commit; rerunning an old failed run uses its old code.

The user confirmed all eight local builds and reported passing tests after the Go formatting fix. No Go code changed for the parameter naming fix, and tests were not rerun for it. The assistant runs only Terraform formatting; validation, plan, apply and destroy remain with the user. Do not mark steps 4a or 4b complete from source presence or plan totals alone.

## Why settings were rebuilt

The previous package was difficult to follow. The user requested complete removal of the package, tests and app wiring, then a fresh rebuild with short comments and fewer layers. The old implementation is historical reference, rather than a template to restore.

| Commit | Purpose |
|---|---|
| `6fa708c` | Checkpoint of the old implementation before removal |
| `8cad269` | Remove the settings package and its wiring |
| `d447982` | Rebuild values, defaults and a single Parameter Store load |
| `964e2f7` | Add five-minute reuse, timeout and failure handling |
| `a58207d` | Make the cached repository follow settings |
| `5b55921` | Connect the settings through Lambda startup |

The current code uses a plain `Settings` value or a `Refresher`. Keep the direct loading flow; do not automatically restore `Always`, `NewFixedSettings`, `CachedSettings`, or the old `Reader`/`Loader` layers.

## Current code

| File | Responsibility |
|---|---|
| [settings/settings.go](../golang/internal/settings/settings.go) | `Settings` holds `CacheEnabled` and `ProductTTL`. `Defaults()` returns cache enabled and a one-hour product TTL. `Settings.Current(ctx, now)` returns those values directly. |
| [settings/parameter_store.go](../golang/internal/settings/parameter_store.go) | `NewClient(ctx)` prepares the SDK client. `Load(ctx, client, path)` reads both parameters with `GetParameters` and converts their text values. |
| [settings/refresh.go](../golang/internal/settings/refresh.go) | `NewRefresher(client, path)` starts with defaults. `Refresher.Current(ctx, now)` reuses values or calls `Load` when due. |
| [repository/cached_product_repo.go](../golang/internal/repository/cached_product_repo.go) | The consumer's `CacheSettings` interface requires `Current(ctx, now) settings.Settings`. Both plain settings and a refresher fit it. Reads follow the supplied settings; writes invalidate copies. |
| [repository/new_store.go](../golang/internal/repository/new_store.go) | `NewStore(ctx, tableName, cacheEndpoint, configPath)` prepares DynamoDB, optional Valkey and the settings choice. |
| [cmd/get_product/main.go](../golang/cmd/get_product/main.go) | Example entrypoint: reads `CONFIG_PATH` and passes it to `NewStore`. The same change is in the other six repository-using entrypoints. |

`Settings.Current` takes context and time to match the shared interface; a plain value does not use those arguments. This lets defaults and unit tests use ordinary data without a separate fixed-settings wrapper.

`Refresher` has four fields: client, path, current settings and last attempt time. One instance is reused within a Lambda execution environment, with `Current` calls made one at a time, as documented on the type.

## Runtime behavior

1. Each repository-using Lambda reads `PRODUCTS_TABLE`, `CACHE_ENDPOINT` and `CONFIG_PATH` during startup. The photo URL Lambdas also read the bucket name.
2. `NewStore` returns the DynamoDB repository directly if there is no cache endpoint or Valkey cannot connect.
3. When Valkey is connected, an empty `CONFIG_PATH` supplies `settings.Defaults()`. A set path prepares an SSM client and `Refresher`.
4. Startup creates these objects without fetching parameter values. A product read calls `Current` through the cached repository.
5. The first refresher call loads both parameters. Calls within five minutes return the remembered values. The next call after five minutes attempts another load.
6. A load has a one-second timeout, or the caller's earlier deadline. Failure logs a WARN and keeps previous values, or defaults before any successful load. The attempt time advances on failure too, preventing another attempt for five minutes. There is no background timer.

| Parameter | Default | Conversion and limits |
|---|---|---|
| `/hands-on/06/dev/cache/enabled` | `true` | Text converted to a boolean; missing or invalid values use the default |
| `/hands-on/06/dev/cache/product-ttl-seconds` | `3600` | Integer seconds converted to a duration; missing or invalid values use the default, while numbers outside 60–86400 use the nearest limit |

The settings copy is held in Lambda memory. Valkey separately holds cached product data.

- With caching off, all three repository read methods go directly to the product store without cache reads or saves.
- With caching on, product copies use `ProductTTL`; all-products and category lists keep thirty minutes.
- Successful writes still invalidate old copies while caching is off, so enabling caching again does not restore those copies.
- Readers are `get_product`, `query_products`, `upload_url` and `image_url`. The two photo URL handlers read a product when preparing a link.
- Writers are `insert_product`, `update_product` and `process_image`. Their handlers do not fetch settings. They share startup setup, but preparing an SSM client does not call `GetParameters`.
- `options` is the eighth Lambda program and needs no repository or settings.

Terraform defines the parameters, `CONFIG_PATH` and SSM permissions using the corrected `/hands-on/06/<stage>` path. The apply has failed and must be retried. The endpoint deployment and runtime settings checks are also unconfirmed.

## Validation already performed

These checks passed during the implementation, from `golang/`:

```bash
go build ./...
go test -tags unit -race ./...
```

On 2026-10-31, the user supplied successful `./build.sh` output for all eight Lambdas, using Go 1.26.5. No tests were rerun by the assistant during this session.

The earlier step 3a check also compiled the integration tier with `go test -tags integration -run '^$' ./...`. This did not run the DynamoDB Local or Valkey service tests. No actual CI result for the rebuilt code has been confirmed in this session. End-to-end tests have not been run here against the rebuilt settings; they need a deployed API and `API_URL`. Current remote CI status has not been checked.

The implementation session used `GOCACHE=/tmp/aws06-settings-go-cache`. This is a local test cache location, not application configuration.

Settings tests cover names and parsing, independent defaults, TTL limits, first loading, reuse, the five-minute boundary, refresh after six minutes, failure/recovery, the one-second timeout, an earlier parent deadline and warning fields. Repository tests cover cache bypass, configured product TTL, thirty-minute list TTL and invalidation while off followed by enabling caching again.

On 2026-11-05 the user reported passing tests after the Go formatting fix. The assistant verified the formatting check locally. The user later supplied an apply failure for both SSM parameters. No complete deployment, remote CI details or live AWS state was independently verified.

## Next implementation work

1. Review the corrected path in `terraform/parameters.tf`. `lambda.tf` and the two IAM parameter ARN references automatically follow it.
2. The user runs `terraform validate` and `terraform plan` from `terraform/`, using the `developer` profile. Inspect remaining changes after the partial apply; do not insist on the earlier endpoint-only count.
3. For CI, commit/push the fix and start a new Apply workflow run from updated `main`. The user owns these actions. Keep deployment checks open until successful results are confirmed.
4. After successful deployment, explain step 5's runtime parameter changes and logs queries before starting that check.

Existing Lambda environments may retain defaults from a failed settings load until another refresh is due. Step 5 allows about five minutes of requests for changed parameters to take effect. The settings WARN query in `docs/logs-insights.md` is still unrun; move it to used queries only after the user actually runs and confirms it.

Runtime-change checks, deployment and destruction follow those steps. Lesson 7, module 2's SDK retry settings, per-attempt timeout and Lambda deadline work remain planned. Its two-second per-attempt limit is separate from the settings loader's existing one-second limit. The decision remains **no circuit breaker**.

Lessons 8–12 are planned, not implemented. Course study is ahead of coding: courses 7–12 are read and planned, and the next Skill Builder course is 13; implementation still resumes in lesson 7. The scope and deferred choices are in `AGENTS.md` and `plan.md`. The older package review remains in progress: storage, models and db are reviewed; other packages have not all been reviewed. The GitHub Actions workflow review is complete and is not the active task.

## Working rules to carry forward

- Work in small steps and explain one issue at a time. The user values being able to follow the code over adding abstractions. A bare number or "next" asks for an explanation. In 06, "proceed" after an explanation authorizes the agreed code change.
- Follow the user's Go style: one action per line, a blank line between a call and its error check, no `if x := ...; condition`, short step comments and `// ----` function dividers. Prefer plain-data test doubles over injected closures.
- Keep plan instructions as actions to follow. Use short, professional wording in summaries and simple first-person wording in learner notes. Avoid manual line wrapping in Markdown paragraphs and bullets.
- The user runs `./build.sh` and all Terraform commands in 06; `terraform fmt` and file reads are allowed. Do not run apply or destroy. Do not mark user checks passed without confirmation.
- Never commit, push or create branches. Propose bare commit messages with files and no attribution trailers. Step 4a is already committed in `e7868bd`; current step 4b edits still need the user commit. Check Git before proposing files.
- Run Go test tiers separately with `unit`, `integration` or `e2e` tags. Plain `go test ./...` runs no tests. Record future module dependency commands in [go-setup.md](./go-setup.md).
- Keep defaults as a plain settings value. Review changes with the user before starting another redesign.

## Related documentation

- [Current lesson 7 summary](./refreshers/07-runtime-settings.md) and [all lesson summaries](./refreshers/index.md).
- [Settings package](../golang/internal/settings/README.md) and [repository package](../golang/internal/repository/README.md).
- [Configuration notes](./notes/07-1-configuration.md).
- [Diagram 15: package relationships](./diagrams/15-go-package-relationships.md), [16: startup and reuse](./diagrams/16-lambda-startup-and-reuse.md), and [32: settings refresh](./diagrams/32-cache-settings-refresh.md).
- [Logs Insights](./logs-insights.md): `settings refresh failed` uses `path` and `err`; its query is still under "Queries to try". Disabled reads do not emit `cache read`, so hit/miss counts only cover the cache path.
- [Workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml) and [tutorial README](../README.md). CI uses the shared OIDC roles: a read-only plan role and an apply role restricted to `main`; deployment and destroy remain manual choices.
- [Reusable new-session prompt](../../handover-prompt.txt).
