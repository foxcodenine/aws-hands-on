# 06 — Session handover

Updated 2026-11-15. Read [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for step checks and evidence. This is the current snapshot; earlier implementation and validation details stay in the plan and Git history.

## Resume here

**Lesson 8, module 2: steps 1, 2 and 3a–3c are written, committed and checked against my supplied Terraform plans. Next is 3d: deploy and check one real product-change event. No module 2 apply or live event delivery is confirmed.**

Explain 3d first and guide me one part at a time. The planned deployment is the manual **apply** workflow on `main`, which builds the Go binaries before applying Terraform. After I confirm deployment, I update a product with `PUT` and inspect `/aws/events/aws-hands-on-06-dev-catalog`. Match the product ID and check `source = catalog.products`, `detail-type = Product Changed` and the before/after values. Seed writes can also create events. Keep 3d unchecked until I confirm both deployment and the real event.

The SNS topic, email subscription, matching email rule and transformer are later steps 4–7, still proposed. Do not start them or repeat the completed module 1 photo/DLQ trial during orientation.

## What is ready

| Part | Source and decisions |
|---|---|
| Step 1: stream | `terraform/dynamodb.tf` enables `NEW_AND_OLD_IMAGES` on the existing Products table. My plan shows an in-place update. |
| Step 2: bus and log | `terraform/eventbridge.tf` defines the catalog bus, catch-all rule, log group with seven-day retention, resource policy and target. We reviewed the five resources individually and clarified their comments. |
| 3a: Pipe DLQ | `terraform/sqs.tf` adds `catalog_pipe_dlq`, a separate standard queue with 14-day retention. |
| 3b: Pipe role | `terraform/iam.tf` adds the role, policy and attachment. Trust is limited to `pipes.amazonaws.com` from my account. Record reads, publishing and failed-record sends are restricted to the Products stream, catalog bus and Pipe DLQ. Only `ListStreams` has `Resource = "*"`, as required for stream discovery. |
| 3c: Pipe | `terraform/pipes.tf` connects those resources. It uses `TRIM_HORIZON`, batches of one, zero batching delay, three customer-error retries and a 3600-second record-age limit. It waits for the IAM attachment and logging target. `RUNNING` is the desired state in configuration, not a confirmed live state. |

The oldest available records are included to avoid missing startup changes. The one-hour age limit leaves time before stream expiry; records already older than that can go straight to the DLQ. AWS internal errors have separate retry handling from the configured customer-error retry count. The plan records the official references and explanations.

## Git, plan and deployed stack

- HEAD checked on 2026-11-15: `97707dc`, which commits 3c, the expected log fields and its passed plan check. Earlier commits contain the stream, bus/logging, Pipe DLQ and role. Git was clean before this handover update; local tracking showed `main` aligned with `origin/main`.
- After this preparation, this handover and `docs/notes/08-1-async.md` need my commit/push. The notes edit replaces an outdated statement that the whole module 2 design is still only proposed. Recheck actual Git status when resuming.
- Local Terraform differs from the last confirmed deployment through five files: `dynamodb.tf`, `eventbridge.tf`, `sqs.tf`, `iam.tf` and `pipes.tf`. Go source and the workflow have no changes between the deployed module 1 implementation commit `3440742` and HEAD.
- My latest plan, supplied on 2026-11-15, shows **10 to add, 9 to change, 0 to destroy**. The updates are the table's stream and eight Lambda package hashes. The cause of the hash differences remains unconfirmed; do not present them as proof of Go source changes.
- Last confirmed deployment/e2e state is module 1, with product and photo e2e tests passed by my confirmation on 2026-11-11. My 2026-11-13 logs/screenshots confirm the deployed photo consumer's five failed attempts, the same notification reaching its DLQ, and an empty main queue. The assistant has not independently queried AWS or the latest CI run.
- Current API: `https://yusqgys9tg.execute-api.eu-west-1.amazonaws.com/dev`. Use `/dev` once. The module 1 test message was last seen in its DLQ; no subsequent deletion or redrive is confirmed.
- **Cleanup remains explicitly deferred**, as agreed on 2026-11-10, so I can reuse the stack. The cache and SSM interface endpoint continue to incur charges. Do not require destruction between lessons or record the current stack as destroyed.

## Checks and documentation

Terraform formatting and whitespace checks passed locally. I supplied the plans; the assistant ran no Terraform init/validation/plan, Go tests, builds or AWS commands for module 2. A standalone validation result was not separately supplied. Deployment and live delivery remain the user-owned 3d check.

[logs-insights.md](./logs-insights.md) documents the expected catalog-event fields, pending live confirmation. The Pipe places the DynamoDB record under `detail`; the product ID is expected at `detail.dynamodb.Keys.id.S`. The top-level EventBridge `id` identifies the event. No catalog-event Logs Insights query has been run. Check the query reference before proposing or running a query, and record one only when actually used.

Module 1 is complete, including its [README wrap-up](../README.md) and [notes](./notes/08-1-async.md). Its filename lesson is recorded there: S3 accepts `.jpg`, while the handler requires `products/{id}/main.jpg`. Module 2's full README/notes wrap-up belongs to its later step 7.

## Other context to preserve

- Lesson 7, module 2 is complete. Keep the two-second SDK HTTP timeout, three total SDK attempts, maximum one-second backoff, earlier handler deadline and no-circuit-breaker decision. Do not repeat its completed failure/recovery checks.
- Keep Parameter Store under `/hands-on/06/<stage>` and defaults as a plain `Settings` value. Do not restore the removed settings API from `6fa708c`. Details are in the [settings README](../golang/internal/settings/README.md) and [configuration notes](./notes/07-1-configuration.md).
- Lesson 7, module 1 step 6's README reconciliation remains separately open. Its runtime checks and prior destroy are confirmed; that earlier destroy does not establish cleanup of the current stack. The old ENI delay is resolved; retaining permissions longer is only a possible future change, not an implemented fix or a confirmed cause.
- Package reviews are paused: storage, models and db are reviewed; the workflow review is complete. Older-tutorial revision is paused after 01, 02a and 02b.
- Courses 7–12 are read and planned; next on Skill Builder is course 13. Continue building in lesson order. Lessons 9–12 are not implemented; their agreement status and future choices remain in the plan.

The [starter prompt](../../handover-prompt.txt) still points to the current rules, handover and plan. Follow `AGENTS.md` for the explicit-only handover workflow.
