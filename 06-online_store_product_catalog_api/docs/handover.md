# 06 — Session handover

Updated 2026-11-11. Read the root [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for the checks. This file records the stopping point and the context needed to resume.

## Resume here

**Current work: lesson 8, module 1, step 4 — queue connection written; user-run validation and plan pending.** The user authorized this step with "okay proceed to 4" on 2026-11-11, after agreeing on batches of up to ten messages and a zero-second batching window. `terraform/iam.tf` adds `aws_iam_policy.image_uploads_consume` allowing ReceiveMessage, DeleteMessage and GetQueueAttributes only on the main queue ARN; `aws_iam_role_policy_attachment.process_image_queue` attaches it to the process-image role. `terraform/lambda.tf` adds `aws_lambda_event_source_mapping.image_uploads` with `batch_size = 10`, `maximum_batching_window_in_seconds = 0` and `ReportBatchItemFailures`. It waits for the role attachment and references the Lambda function, so the handler code update precedes polling. Formatting and whitespace checks pass. Step 4 stays unchecked until the user confirms the plan. The assistant ran no init/validate/plan/apply/destroy, AWS commands, Go tests or deployment checks in this Terraform-only step. HEAD before this step was `8023513`, with a clean working tree; step 3's Go code/tests and progress docs are committed there. The two Terraform changes and current progress docs need the user's commit/push. Next: push to run CI checks and plan, review the new policy/attachment/mapping plus Lambda ZIP changes, then the user runs apply to deploy handler and connection together. The unchanged photo e2e test must confirm recovery; the explicit missing-product/DLQ check is still step 5. The last confirmed deployment remains step 2, with no consumer and a failed photo e2e. No new apply is confirmed.

**Previous implementation: lesson 8, module 1, step 3 — SQS handler built and unit checked locally.** The user authorized step 3 with "okay do it" on 2026-11-11. Three Go files implement it: new `api/image_queue_handler.go`, new tagged `api/image_queue_handler_test.go`, and `cmd/process_image/main.go` registering `ProcessImageQueue`. The new queue handler decodes each S3 notification, skips S3 test messages, reuses `ProcessImage` for photo saves, continues after failures and returns their SQS message IDs in `BatchItemFailures` with a nil function error. Empty or malformed notifications are failures. The existing S3 method keeps its key handling, metadata logic and earlier deadline; per-message contexts use the same original Lambda deadline, not a fresh time budget. Build and the full unit tier passed with `GOCACHE=/tmp/aws06-awsconfig-go-cache`. Six new tests cover success, mixed outcomes, test events, invalid bodies, repository failures and deadlines/request IDs. `logs-insights.md` documents the new `message_id` field and adds it to the unrun all-errors query; no Logs Insights query was run. Step 3 is checked. No dependency or Terraform changes. No AWS, integration/e2e, Lambda build script or deployment checks were run. Both new Go files, the entrypoint and progress docs are now committed in `8023513`. The mapping and role permissions are written as recorded above; their plan check and the subsequent user-run deployment remain.

**Previous deployment: lesson 8, module 1, step 2; photo e2e failure confirmed.** On 2026-11-11 the user supplied a GitHub Actions screenshot: the test and plan jobs are green, and Terraform apply and seeding succeeded. The overall apply job is red because the e2e step failed. `TestProductAPI` passed in 6.29s; `TestProductPhotoFlow` failed in 19.91s because product `69da933b-b410-4459-9ae7-cfaa1f2846e1` had no `image_key` after 15 tries. Step 2 is checked. HEAD is `b69c537`, with a clean working tree before this evidence update. The deployed configuration now routes the filtered S3 notifications to SQS; the deployed handler still accepts direct S3 events and there is no queue event source mapping. There is no consumer to save photo metadata yet. Queue contents have not been independently inspected. This is an incomplete migration, not a failed Terraform apply or a general product API outage. The local handler is now implemented as recorded above; step 4 still needs polling and permissions. Deploy those pieces together, then rerun the unchanged photo e2e test. Do not repeat apply on the same incomplete code, skip the test or claim the whole workflow passed. Cleanup remains deferred.

**Previous check: lesson 8, module 1, step 1 — plan check passed.** The user supplied the GitHub Actions Terraform plan on 2026-11-10. Both SQS queues have the expected names, the main queue has a 60-second visibility timeout and the DLQ has 14-day retention. The inline redrive policy is computed until the DLQ ARN exists; source sets five receives. Step 1 is checked. The plan also replaces the API Gateway deployment snapshot because its redeployment trigger hash changed and updates the existing stage: 3 to add, 1 to change, 1 to destroy. This excerpt does not establish why the hash changed; queue definitions do not reference API Gateway. No apply is confirmed. S3 still invokes `process_image` directly. The step 1 implementation is in `99fdf2a`; the plan confirmation and user's retention comment are committed in `0725cbb`.

**Lesson 7, module 2 is complete; cleanup is intentionally deferred while the user continues with the existing stack.** The user authorized this step with "proceed" on 2026-11-10. The README now has a five-row resilience decision table, with protections, reasons and lesson/step references. New first-person notes are in `docs/notes/07-2-resilience.md`. The row coverage was checked against the code and documented AWS defaults. No application or Terraform changes were needed. On 2026-11-10 the user questioned destroying infrastructure needed for the next lesson, accepted keeping it, and asked to proceed. Step 6 is checked with cleanup explicitly deferred; the stack has not been destroyed. Lesson 8's first queue step is now authorized and written, as recorded above; its remaining steps still need agreement. Module 1's outstanding README wrap-up remains separately recorded below.

Step 5 is complete and checked: the deliberate 503 was confirmed on 2026-11-08, and recovery HTTP 200 plus green e2e tests were confirmed on 2026-11-10. The normal two-second source timeout and test are committed in `1ad90d8`. Do not repeat the failure trial, restoration or recovery deployment. No further lesson 7 recovery deployment is needed; lesson 8 still needs the consumer deployment described above. Preserve the current stack for continuation; cache and SSM interface endpoint charges continue while it exists.

**Last reported stack status, 2026-11-11: S3-to-SQS routing deployed; product API e2e passed, photo e2e failed because the consumer is not connected yet.** The current API URL supplied by the user is `https://yusqgys9tg.execute-api.eu-west-1.amazonaws.com/dev`. At 18:43 UTC on 2026-11-10, GET `/products/prod_001` returned HTTP 200 with Wireless Headphones, price 199.99 and version 1. The user then explicitly confirmed green recovery e2e tests. The earlier 403 was caused by requesting `/dev/dev/products/prod_001`; using `/dev` once fixed the route. The old `nflj3745sh` URL belongs to the earlier trial and is superseded. No final destroy after this recovery has been confirmed.

The one-millisecond failure trial is historical: the user's fresh-ID GET returned HTTP 503, `service_unavailable`, the existing try-again-later message and request ID `cd48b0c5-e8f8-44e0-a7a2-b71c775fd73a` on 2026-11-08. Its e2e failures were expected. The restoration and recovery checks are now complete. Keep the normal two-second timeout in source and test. The queue plan check above has passed; no recovery apply or destroy is needed.

**Resolved destroy delay:** the previous destroy waited beyond the last supplied 18m50s progress line on two Lambda ENIs, the Lambda security group and both private subnets. The user subsequently confirmed it completed; exact total duration was not supplied. The old interfaces were `eni-04d3427fc4525be15` and `eni-0401ef3eece30f6b7`, with AWS-owned `ela-attach-*` attachments despite `RequesterManaged: false`. An all-versions Lambda query returned `[]` for their group. No manual detach/delete was suggested or run. This is historical evidence, not an active cleanup blocker for the new stack. [AWS cleanup guidance](https://repost.aws/knowledge-center/lambda-eni-find-delete) and [HashiCorp's security group documentation](https://registry.terraform.io/providers/hashicorp/aws/latest/docs/resources/security_group) explain that Lambda network cleanup can outlast function deletion; Terraform allows up to 45 minutes.

The old log showed VPC policies and execution roles deleted before ENI cleanup completed. Keeping those permissions until the Lambda security group and subnets are deleted is a possible future hardening, not an implemented fix or a confirmed explanation of the delay. It cannot guarantee faster AWS release. Explain any Terraform change before editing. The assistant's read-only AWS attempt failed because the `developer` profile is unavailable here; all live evidence came from the user's logs, CLI output and screenshot.

HEAD inspected before the queue change on 2026-11-10 is `f9b4bb9`, and Git was clean. It commits the cleanup-deferral docs; the recovery confirmation, resilience table and notes are in `a78ef21`, and the two-second restoration is in `1ad90d8`. The new `terraform/sqs.tf` and current progress docs need the user's own commit/push to transfer them to another computer. `terraform fmt -check` passed for the queue file, and `git diff --check` passed. No Terraform init, validation, plan, apply or destroy was run by the assistant; no Go changes or tests were needed. Preserve any later user edits. `products.http` may still contain the old trial URL; use the current API URL above when trying requests.

## Moving to another computer

The two-second restoration is already committed and pushed in `1ad90d8`. The user must commit/push the latest progress documentation to transfer this completed-check status to another computer. The assistant never commits, pushes or creates branches. The root starter prompt points to this handover and the plan; actual Git state takes precedence over older commit snapshots.

On the other computer, the user checks status and pulls their commits. The next agent checks Git and the source/test against this handover. A checkout still at `140cf1d` has the old one-millisecond trial and needs the user's newer commits. With the current work transferred, step 6's documentation is already written. Respect the cleanup deferral rather than requiring destroy, rewriting the notes or repeating the live checks.

The completion and step 6 documentation edits did not change Go code, rerun tests, build Lambdas or inspect the AWS account. The assistant read current code and saved course samples, and checked official AWS documentation for retry behavior. Recovery evidence is user-supplied HTTP output and explicit e2e confirmation. The earlier Go build/unit results below are historical. Cleanup of the current stack is intentionally deferred for continuation.

## Implemented so far

Step 4 is complete and committed: `isTemporary` recognizes throttling and timeouts in all six DynamoDB repository methods and maps them to `ErrUnavailable`, producing the existing structured HTTP 503. Other unexpected errors remain 500. Local handler tests cover this path through the real repository and SDK with a fixed HTTP client.

All seven repository-using handlers already call `requestContext(ctx)` once and defer cancel. Their repository and signing calls share the earlier deadline; `ProcessImage` uses it for the whole event and still returns errors for asynchronous retry. Contexts without deadlines stay unchanged; `options` needs no change.

Steps 1a–2 established the normal two-second HTTP timeout, standard retries, three total attempts and maximum one-second backoff for DynamoDB, S3 and Parameter Store. The normal timeout is restored, committed and recovery checked. Parameter Store keeps its one-second overall read context.

Module 1's steps through 5 are checked. The user thought step 6 was complete in the other session, but its README wrap-up still needs reconciliation with the local docs. The earlier destroy is now confirmed complete by the user; the stack was then recreated for module 2's trial. Do not tick the whole module 1 step 6 without confirming its documentation. Do not repeat the completed settings-toggle checks.

The deployed configuration uses `/hands-on/06/<stage>`. The old `aws-hands-on` prefix failed because Parameter Store reserves names beginning with `aws` or `ssm`. The shared Terraform local drives parameter names, Lambda `CONFIG_PATH` and IAM ARN references. Keep this corrected prefix.

The SSM interface endpoint is defined in both private subnets, with private DNS, VPC DNS hostnames and an endpoint security group allowing TCP 443 from the Lambda group. The user reported a successful apply of these changes. The assistant has not independently inspected AWS; runtime evidence comes from the user's CLI output and logs.

Steps 1a, 1b, 2, 3a, 3b and 4 are committed in `3508397`, `cf04c58`, `d3f3860`, `8171f10`, `060d921` and `f2abeae` respectively. Step 5's trial is in `140cf1d` and restoration in `1ad90d8`. The completion notes are committed in `a78ef21`. The prior application implementation is in `c61460b`; module 1 verification and reviewed notes are in `5e9a6d4`. Inspect Git when resuming and preserve any uncommitted work.

The README and lesson summaries now reflect module 2's completed timeout/recovery check and written decision table/notes. Module 1's fuller README wrap-up has not been reconciled with the user's tentative step 6 completion report. `handover-prompt.txt` directs new sessions to current context and distinguishes implementation, validation and cleanup. The current stack is being kept for the next lesson. The user runs any eventual cleanup, never the assistant.

The cache baseline is confirmed by the user's 2026-11-05 Logs Insights screenshot: two misses and six hits across `prod_001` and `prod_002`, with hits around 1.3–1.4 ms. After switching caching off and deleting older logs, the user supplied a query result with three scanned records and no `cache read` matches, then acknowledged this expected behavior. Their Terraform plan has no SSM parameter changes while the value is false; it separately proposes Lambda package and API deployment changes, described below.

On 2026-11-06 the user restored `/hands-on/06/dev/cache/enabled` to `true` with `put-parameter`, which returned version 8 and Standard tier. `get-parameter` returned `true`. Their subsequent `get_product` results show three hits for `prod_001` at 14:42–14:43 UTC, taking 1.771, 1.592 and 1.606 ms. Cache reads have returned after restoring the setting. The user then ran the settings-refresh warning query for `get_product` over the last hour and reported no rows. Both queries now have line-by-line explanations in `docs/logs-insights.md`, as requested. Finally, the user explicitly confirmed HTTP 200 for both cache settings and supplied two screenshots showing `200 OK` and the `prod_001` JSON. Step 5 is now checked. Do not repeat the toggle or warning check without a reason.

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
| [api/request_context.go](../golang/internal/api/request_context.go) | `requestContext(ctx)` reserves one second before the parent deadline, preserving contexts without deadlines. All seven repository-using handlers call it once and defer cancel. |
| [repository/product_repo.go](../golang/internal/repository/product_repo.go) | All six DynamoDB methods use `isTemporary` to map throttling and timeout errors to `ErrUnavailable`. API handlers already return 503 for this sentinel; other unexpected errors remain 500. |
| [awsconfig/awsconfig.go](../golang/internal/awsconfig/awsconfig.go) | `Load(ctx)` prepares SDK configuration for DynamoDB, S3 and Parameter Store. The normal two-second HTTP timeout is restored and recovery checked. Retries remain three total attempts with at most one-second backoff and a separate retryer per client. |
| [settings/settings.go](../golang/internal/settings/settings.go) | `Settings` holds `CacheEnabled` and `ProductTTL`. `Defaults()` returns cache enabled and a one-hour product TTL. `Settings.Current(ctx, now)` returns those values directly. |
| [settings/parameter_store.go](../golang/internal/settings/parameter_store.go) | `NewClient(ctx)` prepares the SDK client. `Load(ctx, client, path)` reads both parameters with `GetParameters` and converts their text values. |
| [settings/refresh.go](../golang/internal/settings/refresh.go) | `NewRefresher(client, path)` starts with defaults. `Refresher.Current(ctx, now)` reuses values or calls `Load` when due. |
| [repository/cached_product_repo.go](../golang/internal/repository/cached_product_repo.go) | The consumer's `CacheSettings` interface requires `Current(ctx, now) settings.Settings`. Both plain settings and a refresher fit it. Reads follow the supplied settings; writes invalidate copies. |
| [repository/new_store.go](../golang/internal/repository/new_store.go) | `NewStore(ctx, tableName, cacheEndpoint, configPath)` prepares DynamoDB, optional Valkey and the settings choice. |
| [cmd/get_product/main.go](../golang/cmd/get_product/main.go) | Example entrypoint: reads `CONFIG_PATH` and passes it to `NewStore`. The same change is in the other six repository-using entrypoints. |

`Settings.Current` takes context and time to match the shared interface; a plain value does not use those arguments. This lets defaults and unit tests use ordinary data without a separate fixed-settings wrapper.

`Refresher` has four fields: client, path, current settings and last attempt time. One instance is reused within a Lambda execution environment, with `Current` calls made one at a time, as documented on the type.

## Runtime behavior

All product and photo handlers prepare the request context before validation or dependency calls. The same context reaches the repository, cache, settings reader and photo signer through the existing calls. Its deadline limits work that honors context cancellation; it does not change Lambda's configured timeout. A DynamoDB deadline or HTTP timeout now maps to `ErrUnavailable` and the existing structured 503 response. The cache and settings still use their own fallback behavior; signing errors keep their existing response handling. `ProcessImage` returns its errors for asynchronous retry as before.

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

Terraform defines the parameters, `CONFIG_PATH` and SSM permissions using the corrected `/hands-on/06/<stage>` path. The user confirmed a successful apply after correcting the prefix. Cache reads stopped while disabled and returned after restoring true. The warning query returned no rows for `get_product` in the selected hour, and the user confirmed HTTP 200 for both cache settings. This completes the step 5 runtime check, not a full integration or e2e test run.

## Validation already performed

**Module 2, step 6 documentation, 2026-11-10:** the README table has all five required rows: DynamoDB, Valkey cache, Parameter Store, S3 presigning and the S3 photo trigger. Each has protections, a reason and its originating lesson/step. The notes explain all four course protections, the SDK choice, timing, error mapping, fallback and deferred features. Code and saved samples were read, and AWS's documented asynchronous retry defaults were checked. `git diff --check` passed. No new Go tests or infrastructure commands were appropriate for these documentation-only edits. Cleanup was subsequently deferred by the user for continuation; no destroy is claimed.

**Module 2, step 5 complete by user confirmation, 2026-11-10:** the user supplied HTTP 200 and expected `prod_001` JSON from the new `yusqgys9tg` API at 18:43 UTC, then explicitly confirmed the recovery workflow's e2e tests passed. Together with the earlier structured 503, this completes step 5. The source/test restoration is committed in `1ad90d8`. The assistant did not rerun Go tests or query AWS/CI to record this result. A final destroy has not been confirmed.

**Earlier module 2, step 5 failure and local restoration, 2026-11-08:** the user's workflow screenshot shows the trial's expected e2e failures with 503s. Their fresh-ID request returned the structured 503 with a request ID at 19:41 UTC. The assistant restored the source and test to two seconds and ran `go build ./...` and `go test -tags unit ./...` with `GOCACHE=/tmp/aws06-awsconfig-go-cache`; both passed. No new dependencies or workflow/Terraform changes. The assistant did not deploy or run AWS queries for this verification. No new Logs Insights query was used. Recovery was subsequently confirmed on 2026-11-10, as recorded above.

**Earlier module 2, step 5 preparation, 2026-11-08:** `go build ./...` and `go test -tags unit ./...` passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`, with the temporary one-millisecond timeout and matching test expectation. This verified local configuration and existing unit behavior. No dependencies, workflow or Terraform files changed. The assistant ran no Terraform/AWS commands, `./build.sh`, integration/e2e tests or remote CI checks during preparation. The later live failure and recovery confirmations supersede this preparation status; step 5 is now complete.

**Module 2, step 4, 2026-11-08:** `go build ./...` and `go test -tags unit ./...` passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`. The classifier tests include wrapped deadlines, the SDK's deadline wrapper, HTTP timeouts, both AWS timeout codes, existing throttling codes and negative cases for ordinary cancellation, non-timeout connection errors, other AWS errors and nil. Thirty repository cases exercise five failure types across all six DynamoDB methods. Two GET handler cases use the real repository and SDK with a plain HTTP test double: both an expired request and an HTTP timeout return 503 with the unchanged JSON message, `service_unavailable` and `request_id`. An expired request makes zero HTTP attempts. The tests do not sleep or contact AWS. No new dependencies, Terraform/AWS commands, `./build.sh`, integration/e2e runs or remote CI checks were added or run. The live timeout behavior remains unconfirmed until step 5.

**Module 2, step 3b, 2026-11-08:** `go build ./...` and `go test -tags unit ./...` passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`. `api/handler_context_test.go` uses plain-data repository and signer structs that record received contexts. Eight cases cover all seven handlers, including both query branches and an S3 event with two records. They verify dependency calls receive one shared deadline exactly one second before Lambda's, retain the request ID, and see the request context canceled after the handler returns while the parent stays active. Existing tests without deadlines still pass. These are local unit checks, not deployed deadline verification. No dependencies, AWS or Terraform commands, `./build.sh`, integration/e2e runs or remote CI checks were added or run.

**Module 2, step 3a, 2026-11-08:** `go build ./...` and `go test -tags unit ./...` passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`. Three tests in `api/request_context_test.go` cover subtracting one second, preserving Lambda request IDs, cancellation of the child without canceling the parent, immediate expiry when the remaining budget is less than one second, and unchanged contexts without deadlines. No sleeps or AWS calls are needed. Only the helper is tested here; handler propagation tests belong to 3b. No dependencies, Terraform, AWS commands, `./build.sh`, integration/e2e tests or remote CI checks were added or run.

**Module 2, step 2, 2026-11-08:** `go build ./...` and `go test -tags unit ./...` passed using `GOCACHE=/tmp/aws06-awsconfig-go-cache`. `TestLoadConfiguration` now checks the HTTP client's two-second timeout as well as the existing retry assertions. The settings unit tests, including the one-second refresh deadline and earlier parent deadline, passed too. Files were formatted and no dependencies changed. No live AWS calls, Terraform commands, `./build.sh`, integration/e2e tests or remote CI checks were run. These checks verify local configuration and existing unit behavior; deployed timeout verification remains in module 2's step 5.

**Module 2, step 1b, 2026-11-07:** `go build ./...` and `go test -tags unit ./...` passed, using the same Go version and cache recorded for step 1a below. `awsconfig_test.go` has the `unit` tag and Arrange / Act / Assert comments. It isolates local AWS files and supplies test credentials without making service requests. The test checks standard mode, three total attempts, delays within one second and fresh retryers for separate clients, despite conflicting retry environment variables. No new dependencies, AWS calls, Terraform commands, integration/e2e tests or `./build.sh` runs were needed.

**Module 2, step 1a, 2026-11-07:** `go build ./...` and `go test -tags unit ./...` passed from `golang/`, using Go 1.27.3 and `GOCACHE=/tmp/aws06-awsconfig-go-cache`. The four changed Go files were formatted. The new function delegates directly to the existing SDK loader; no new tests or dependencies were added. Step 1a is checked in the plan. No integration/e2e tests, `./build.sh`, Terraform commands, AWS calls or remote CI checks were run in this session. The earlier validation below is historical.

These checks passed during the implementation, from `golang/`:

```bash
go build ./...
go test -tags unit -race ./...
```

On 2026-10-31, the user supplied successful `./build.sh` output for all eight Lambdas, using Go 1.26.5. Later local checks are recorded separately above.

The earlier module 1 step 3a check compiled the integration tier with `go test -tags integration -run '^$' ./...`, without running the DynamoDB Local or Valkey service tests. A passing integration job has not been independently inspected in this session. Module 2's trial e2e execution is now confirmed from the user's screenshot and failed with the expected 503s. A green recovery e2e run has not yet been supplied. The assistant has not queried remote CI or run e2e tests directly.

The implementation session used `GOCACHE=/tmp/aws06-settings-go-cache`. This is a local test cache location, not application configuration.

Settings tests cover names and parsing, independent defaults, TTL limits, first loading, reuse, the five-minute boundary, refresh after six minutes, failure/recovery, the one-second timeout, an earlier parent deadline and warning fields. Repository tests cover cache bypass, configured product TTL, thirty-minute list TTL and invalidation while off followed by enabling caching again.

On 2026-11-05 the user reported passing tests after the Go formatting fix, then supplied an apply error for both parameter names. After the prefix was corrected, the user confirmed applying without errors. No live AWS inspection, remote CI details or runtime setting-change results were independently verified by the assistant.

## Next implementation work

1. Lesson 8, module 1, steps 1–3 are checked. Step 3 is committed in `8023513`; step 4 is written but awaits the user's validation/plan check. Expected additions are the consumer IAM policy, role attachment and SQS event source mapping, plus Lambda ZIP changes to deploy the queue handler. The plan may contain other pending changes; review them before the user runs apply. The assistant never commits or deploys.
2. Module 2 step 6 is checked: its documentation check passed, and the user explicitly deferred cleanup to reuse the stack. Do not ask for destroy as a prerequisite to the next lesson. The assistant never runs destruction.
3. After the user confirms step 4's plan, tick it and guide their apply workflow and step 5 live checks: confirm photo metadata is saved and e2e is green, then send a missing-product upload and inspect its message in the DLQ after five receives. Do not mark recovery or DLQ delivery complete from source or a plan alone. Keep the no-circuit-breaker decision.
4. Reconcile module 1's step 6 documentation with the user's other session. The prior destroy was confirmed complete, but the stack is now deployed again. Do not repeat module 1's completed runtime checks.
5. The earlier module 1 Terraform plan preserved the manually edited parameter but separately proposed Lambda ZIP and API Gateway deployment changes. Their cause was not established at the time; module 2 now intentionally changes the Lambda binaries, so do not confuse those planned deployments with the old settings-only check.

Existing Lambda environments may retain defaults from a failed settings load until another refresh is due. Step 5 allows about five minutes of requests for changed parameters to take effect. The settings WARN query has now been used; no rows means no matching warnings in the selected logs and time range, not proof that all functions refreshed successfully.

Module 1's runtime-change checks are complete. Module 2's shared AWS configuration, explicit retries, normal two-second HTTP timeout, handler request deadlines and timeout-to-503 mapping are built and checked, including the deliberate live 503 and recovery HTTP 200/e2e pass. Step 6's decision table and notes are complete; cleanup is intentionally deferred for continuation. The decision remains **no circuit breaker**.

Lesson 8 has deployed the queues and S3-to-SQS routing and built/unit checked the queue handler locally, with the event source mapping now written but not confirmed deployed; its remaining steps and lessons 9–12 are planned, not implemented. Course study is ahead of coding: courses 7–12 are read and planned, and the next Skill Builder course is 13; lesson 8, module 1, step 4 awaits the user's plan check, while lesson 7, module 1's README wrap-up remains recorded separately. The scope and deferred choices are in `AGENTS.md` and `plan.md`. The older package review remains in progress: storage, models and db are reviewed; other packages have not all been reviewed. The GitHub Actions workflow review is complete and is not the active task.

## Working rules to carry forward

- Work in small steps and explain one issue at a time. The user values being able to follow the code over adding abstractions. A bare number or "next" asks for an explanation. In 06, "proceed" after an explanation authorizes the agreed code change.
- Follow the user's Go style: one action per line, a blank line between a call and its error check, no `if x := ...; condition`, short step comments and `// ----` function dividers. Prefer plain-data test doubles over injected closures.
- Keep plan instructions as actions to follow. Use short, professional wording in summaries and simple first-person wording in learner notes. Avoid manual line wrapping in Markdown paragraphs and bullets.
- The user runs `./build.sh` and all Terraform commands in 06; `terraform fmt` and file reads are allowed. Do not run apply or destroy. Do not mark user checks passed without confirmation.
- Never commit, push or create branches. Propose bare commit messages with files and no attribution trailers. Step 4a is committed in `e7868bd`; the prefix correction and step 4b are committed in `c61460b`. Check Git before proposing files.
- Run Go test tiers separately with `unit`, `integration` or `e2e` tags. Plain `go test ./...` runs no tests. Record future module dependency commands in [go-setup.md](./go-setup.md).
- Keep defaults as a plain settings value. Review changes with the user before starting another redesign.

## Related documentation

- [Current lesson 7 summary](./refreshers/07-runtime-settings.md) and [all lesson summaries](./refreshers/index.md).
- [Settings package](../golang/internal/settings/README.md) and [repository package](../golang/internal/repository/README.md).
- [Configuration notes](./notes/07-1-configuration.md).
- [Resilience notes](./notes/07-2-resilience.md) and the [README decision table](../README.md#resilience-decisions).
- [Diagram 15: package relationships](./diagrams/15-go-package-relationships.md), [16: startup and reuse](./diagrams/16-lambda-startup-and-reuse.md), and [32: settings refresh](./diagrams/32-cache-settings-refresh.md).
- [Logs Insights](./logs-insights.md): `settings refresh failed` uses `path` and `err`; its query is now under "Queries I've used", with the user's no-rows result and line-by-line explanations. Disabled reads do not emit `cache read`, so hit/miss counts only cover the cache path.
- [Workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml) and [tutorial README](../README.md). CI uses the shared OIDC roles: a read-only plan role and an apply role restricted to `main`; deployment and destroy remain manual choices.
- [Reusable new-session prompt](../../handover-prompt.txt).
