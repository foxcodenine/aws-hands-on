# 06 — Session handover

Updated 2026-11-04. Read the root [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for the checks. This file records the stopping point and the context needed to resume.

## Resume here

Lesson 7, module 1's Go settings implementation is rebuilt through **step 3b — Pass settings into the Lambdas**, with that step's checks passed. **Step 4a — The parameters and permissions** now has uncommitted Terraform code in the working tree; its review and user plan check remain unconfirmed. Resume with those existing changes, rather than writing them again.

- Steps 0, 1, 2, 3a and 3b are checked in the plan.
- Go build and unit tests passed during implementation. On 2026-10-31, the user confirmed all eight Lambda builds from `./build.sh`.
- Step 4a's code defines the parameters, `CONFIG_PATH` and scoped SSM access. Step 4a remains unticked because no user `terraform plan` result has been confirmed.
- Step 4b's private SSM endpoint, endpoint security group and private DNS/VPC setting are not implemented.
- Lessons 3–6 were deployed and tested. The stack was last recorded as destroyed on 2026-10-09; AWS has not been rechecked during this rebuild or handover.

HEAD inspected on 2026-11-04 is `d2606f4` (`update project progress`), after `0971a0a` (the earlier handover). The Go startup wiring was committed in `5b55921` (`feat(06): wire Parameter Store settings into Lambda startup`). `d2606f4` includes progress documentation and explanatory Go comments. The earlier handover's uncommitted README and Go edits are no longer pending.

Before this documentation update, Git showed only these implementation changes:

- New, untracked [terraform/parameters.tf](../terraform/parameters.tf): `local.config_path = "/aws-hands-on/06/${var.stage}"`; two Standard String parameters with initial values `true` and `3600`, each with `ignore_changes = [value]`.
- Modified [terraform/iam.tf](../terraform/iam.tf): a `settings_read` policy allowing `ssm:GetParameters` on the two parameter ARNs; attachments to the shared read role and the separate `upload_url` and `image_url` roles. Writers receive no attachment. The shared read role also serves `options`, which makes no settings calls.
- Modified [terraform/lambda.tf](../terraform/lambda.tf): `CONFIG_PATH = local.config_path` in the shared environment, and an added dependency on the settings policy attachments.

Preserve these changes. Their contents were inspected for this handover, but this session did not complete an implementation review or run Terraform. No user plan, deployment or runtime check for step 4a has been confirmed. The current request was to update continuation documentation; no implementation changes were authorized or made during this session.

The user confirmed the build on 2026-10-31: Go 1.26.5 was downloaded and all eight Lambda programs printed successful `built` lines. Step 3b is checked. The earlier handover asked for a review of `new_store.go` and one entrypoint; completion of that review is not confirmed in this session. Do not infer which earlier explanations the user has finished from the Terraform files alone.

The user reviewed `Settings`, `Defaults`, `NewClient` and `Load`, and said they understood the rebuild. The repository and startup changes were then authorized and implemented. Avoid restarting the whole settings explanation unless requested. Review the existing step 4a changes with the user one small part at a time; return to startup code if needed for understanding.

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
| `/aws-hands-on/06/dev/cache/enabled` | `true` | Text converted to a boolean; missing or invalid values use the default |
| `/aws-hands-on/06/dev/cache/product-ttl-seconds` | `3600` | Integer seconds converted to a duration; missing or invalid values use the default, while numbers outside 60–86400 use the nearest limit |

The settings copy is held in Lambda memory. Valkey separately holds cached product data.

- With caching off, all three repository read methods go directly to the product store without cache reads or saves.
- With caching on, product copies use `ProductTTL`; all-products and category lists keep thirty minutes.
- Successful writes still invalidate old copies while caching is off, so enabling caching again does not restore those copies.
- Readers are `get_product`, `query_products`, `upload_url` and `image_url`. The two photo URL handlers read a product when preparing a link.
- Writers are `insert_product`, `update_product` and `process_image`. Their handlers do not fetch settings. They share startup setup, but preparing an SSM client does not call `GetParameters`.
- `options` is the eighth Lambda program and needs no repository or settings.

The uncommitted Terraform configuration now sets `CONFIG_PATH`; before those changes it selected defaults by leaving the path unset. The new configuration has no confirmed deployment or AWS test. The SSM network endpoint is still missing, so step 4a alone does not provide the private network route needed for settings reads.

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

This session only read files and Git state and updated documentation. No Go build, tests, `./build.sh`, Terraform commands (including formatting), AWS calls or remote CI checks were run. The previous checks are recorded here as prior results, rather than new runs.

## Next implementation work

Start with **lesson 7, module 1, Part B, step 4a — The parameters and permissions** already present in the working tree:

1. Check Git status again and inspect the three files listed above. Review their existing changes with the user, one part at a time; do not recreate them. Explain any issue before editing it.
2. Give the user the Terraform commands and expected output for step 4a. The user runs all Terraform commands except formatting. No plan result has been supplied here, and the checkbox must remain unticked until the user confirms the check.
3. A successful plan should include the two parameters, the settings policy and its three attachments, and `CONFIG_PATH` on the Lambdas. If the stack is still destroyed, it will also include recreation of the existing stack; do not expect a plan containing only step 4a's additions.
4. After the review and confirmed check, propose the step 4a commit with its three Terraform files; the user commits. Then explain step 4b before implementing it. Do not deploy step 4a alone as the completed settings feature.

Step 4b separately adds the private SSM interface endpoint in both private subnets, its security group allowing HTTPS from the Lambda group, private DNS and `enable_dns_hostnames = true` on the VPC. None of these changes is in `terraform/vpc.tf` yet. The existing DynamoDB gateway endpoint does not reach Parameter Store. These AWS changes have no confirmed plan or deployment; all Terraform commands in 06 belong to the user, except formatting.

Runtime-change checks, deployment and destruction follow those steps. Lesson 7, module 2's SDK retry settings, per-attempt timeout and Lambda deadline work remain planned. Its two-second per-attempt limit is separate from the settings loader's existing one-second limit. The decision remains **no circuit breaker**.

Lessons 8–12 are planned, not implemented. Course study is ahead of coding: courses 7–12 are read and planned, and the next Skill Builder course is 13; implementation still resumes in lesson 7. The scope and deferred choices are in `AGENTS.md` and `plan.md`. The older package review remains in progress: storage, models and db are reviewed; other packages have not all been reviewed. The GitHub Actions workflow review is complete and is not the active task.

## Working rules to carry forward

- Work in small steps and explain one issue at a time. The user values being able to follow the code over adding abstractions. A bare number or "next" asks for an explanation. In 06, "proceed" after an explanation authorizes the agreed code change.
- Follow the user's Go style: one action per line, a blank line between a call and its error check, no `if x := ...; condition`, short step comments and `// ----` function dividers. Prefer plain-data test doubles over injected closures.
- Keep plan instructions as actions to follow. Use short, professional wording in summaries and simple first-person wording in learner notes. Avoid manual line wrapping in Markdown paragraphs and bullets.
- The user runs `./build.sh` and all Terraform commands in 06; `terraform fmt` and file reads are allowed. Do not run apply or destroy. Do not mark user checks passed without confirmation.
- Never commit, push or create branches. Propose bare commit messages with the relevant files and no attribution trailers. HEAD at this handover is `d2606f4`; step 4a's three Terraform files and this documentation update remain uncommitted. The user must commit and push the files they want to carry to another machine. An untracked `parameters.tf` will not travel with a pull unless the user adds and commits it first.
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
