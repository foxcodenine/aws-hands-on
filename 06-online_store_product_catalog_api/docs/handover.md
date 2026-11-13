# 06 — Session handover

Updated 2026-11-13. Read [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for step checks and their evidence. This is the current snapshot; earlier implementation and validation details stay in the plan and Git history.

## Resume here

**Lesson 8, module 1 is complete: all six steps are checked, with cleanup explicitly deferred. Next is module 2, step 1, after explanation and agreement.**

I confirmed the deployed queue mapping and green e2e tests, including `TestProductPhotoFlow`, on 2026-11-11. On 2026-11-13 I supplied logs showing five failed attempts for `products/not-a-product/main.jpg`, roughly a minute apart, all with message ID `04c5dd53-8c9b-4803-92ee-0d3e916ee276`. My screenshots show that same message in the DLQ and zero available messages and zero in flight in the main queue. Step 5 is complete; do not repeat the upload, apply, photo test or DLQ trial.

The README wrap-up and [module 1 notes](./notes/08-1-async.md) are written, and the completed DLQ follow-up is removed from "After the course". Step 6 is complete with cleanup deferred. The notes cover the course's queues, topics and compensation ideas, how each applies to 06, the Go implementation and the live check.

**Next small step:** explain and agree lesson 8, module 2, step 1: enable DynamoDB Streams on the Products table with `NEW_AND_OLD_IMAGES`. The overall scope is agreed, but its implementation steps are still proposed. Read that plan section before editing; do not start implementation during orientation. The proposed flow is DynamoDB Streams → EventBridge Pipes → a custom bus → a rule → SNS email. Module 2 is not built yet.

## Git and deployed stack

- HEAD checked on 2026-11-13: `7e28189`, which commits the explicit handover workflow and earlier deployment confirmations. The queue-to-Lambda implementation is in `3440742`; the SQS handler is in `8023513`.
- Four documentation files need my commit/push: `README.md`, `docs/plan.md`, new `docs/notes/08-1-async.md` and this handover, all under `06-online_store_product_catalog_api/`. Recheck actual Git status when resuming.
- There are no uncommitted implementation or test changes. Go, Terraform and the workflow also have no changes between implementation commit `3440742` and HEAD. No local source difference from the last confirmed deployment is known; live AWS state has not been independently checked.
- Last runtime evidence, 2026-11-13: the deployed photo consumer retried the deliberately failing notification and it reached the DLQ. Last full product/photo e2e confirmation is 2026-11-11. The assistant has not independently inspected AWS or the latest CI logs. The test message was last seen in the DLQ; no subsequent deletion or redrive has been confirmed.
- Current API: `https://yusqgys9tg.execute-api.eu-west-1.amazonaws.com/dev`. Use `/dev` once; older trial URLs are superseded.
- **Cleanup remains explicitly deferred**, as agreed on 2026-11-10, so I can reuse the stack. The cache and SSM interface endpoint continue to incur charges. Do not require destruction between lessons or record the current stack as destroyed.

## Context to preserve

- The photo flow is S3 → SQS → Lambda, with a separate SQS DLQ and partial batch responses. The mapping uses up to ten messages, a zero-second batch window and `ReportBatchItemFailures`. `ProcessImageQueue` decodes notifications, skips S3 test messages, reuses `ProcessImage` and returns failed SQS message IDs while continuing the batch. There is no SNS topic in module 1.
- S3's filter accepts `.jpg`; the handler requires `products/{id}/main.jpg`. My `.jpeg` upload did not match the filter, and `red_fox.jpg` was skipped with a warning. Only `main.jpg` reached the intended missing-product error. These were filename issues, not a broken consumer.
- The step 3 Go build and full unit tier passed locally. Step 4's Terraform formatting and whitespace checks passed; deployment and good-photo e2e evidence came from me. Integration results were not separately inspected by the assistant. Detailed results are in the lesson 8 plan section.
- Lesson 7, module 2 is complete, including the deliberate 503, recovery HTTP 200/e2e pass, README resilience table and [resilience notes](./notes/07-2-resilience.md). Keep the normal two-second SDK HTTP timeout, three total attempts, maximum one-second backoff, shared earlier handler deadline and no-circuit-breaker decision. Do not repeat the old failure trial.
- Keep Parameter Store under `/hands-on/06/<stage>` and settings defaults as a plain `Settings` value. Startup and writers do not fetch settings; reads refresh them at most once every five minutes. Do not restore the removed settings API from `6fa708c`. See the [settings README](../golang/internal/settings/README.md) and [configuration notes](./notes/07-1-configuration.md).
- Check [logs-insights.md](./logs-insights.md) whenever a query or log-field change comes up. The queue handler's `message_id` field is documented there. No new Logs Insights query was run for the queue implementation or confirmation.

## Other outstanding work

- Lesson 7, module 1 step 6: reconcile the README wrap-up with my earlier session before checking the whole step. Its runtime checks and prior destroy are confirmed. That destroy was followed by a new deployment; it does not establish cleanup of the current stack.
- The earlier destroy delay is resolved. Lambda ENIs delayed network deletion; preserving role permissions longer is only a possible future change, not an implemented fix or a confirmed cause. No manual ENI detach/delete was suggested or run.
- Package reviews are paused: `internal/storage`, `internal/models` and `internal/db` are reviewed and have package READMEs. The workflow review is complete. Older-tutorial revision is also paused: 01, 02a and 02b are done.
- Courses 7–12 are read and planned; next on Skill Builder is course 13. Continue building in lesson order. Lesson 8, module 2 and lessons 9–12 are not implemented. Agreement status, future choices and the later frontend idea live in [plan.md](./plan.md); read the relevant section when that lesson starts.

## This session's checks

The assistant changed documentation only, checked the saved course samples and source, verified official AWS behavior, and checked local links and whitespace. I performed the live upload, log inspection and SQS inspection recorded above. No Go tests, builds, Terraform commands or AWS commands were run by the assistant. The starter prompt still points to the current rules, handover and plan; no rewrite is needed. Follow `AGENTS.md` for the explicit-only handover workflow.

Useful entry points: [tutorial README](../README.md), [lesson summaries](./refreshers/index.md), [workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml) and [new-session prompt](../../handover-prompt.txt).
