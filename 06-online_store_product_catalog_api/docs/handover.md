# 06 — Session handover

Updated 2026-11-13. Read [AGENTS.md](../../AGENTS.md) for working rules and [plan.md](./plan.md) for step checks and their evidence. This is the current snapshot; earlier implementation and validation details stay in the plan and Git history.

## Resume here

**Lesson 8, module 1: steps 1–4 are checked and deployed. Step 5 is partly checked; the deliberate failing-message/DLQ test is next.**

I confirmed on 2026-11-11 that the S3 queue policy and SQS-to-`process_image` mapping are deployed and enabled. The mapping uses a maximum batch size of 10, a zero-second batch window and `ReportBatchItemFailures`. I also confirmed the apply workflow's e2e tests passed, including `TestProductPhotoFlow`. The earlier missing-consumer photo failure is resolved. No repeat apply or good-photo check is needed.

The remaining check is to upload `products/not-a-product/main.jpg` directly to the product-images bucket, observe repeated processing failures, confirm the notification reaches the DLQ after five receives, and confirm the main queue is empty. Allow roughly five minutes with the 60-second visibility timeout. The normal upload-URL API expects an existing product, so it is not the route for this deliberate failure. Explain and guide one part at a time. Do not upload or receive queue messages on my behalf without authorization. Keep step 5 unchecked until I confirm the remaining evidence.

## Git and deployed stack

- HEAD checked on 2026-11-13: `3440742`, the queue-to-Lambda connection. The SQS handler is committed in `8023513`. Implementation through step 4 is committed.
- Five documentation files need my commit/push: `AGENTS.md`, new `AGENTS_PREPARE_HANDOVER.md`, `handover-prompt.txt`, this handover and `docs/plan.md`. They contain the explicit handover workflow and the previously supplied step 4/photo-flow confirmations. There are no uncommitted implementation or test changes. Recheck actual Git status when resuming.
- Local Go and Terraform source has no changes from HEAD, which contains the implementation I last confirmed deployed. Live AWS state has not been independently checked; the latest deployment evidence remains my 2026-11-11 confirmation.
- Last reported stack status, 2026-11-11: deployed, with product and photo e2e tests passing by my confirmation. The assistant has not independently inspected AWS or the latest CI logs.
- Current API: `https://yusqgys9tg.execute-api.eu-west-1.amazonaws.com/dev`. Use `/dev` once; older trial URLs are superseded.
- **Cleanup remains explicitly deferred**, as agreed on 2026-11-10, so I can reuse the stack. The cache and SSM interface endpoint continue to incur charges. Do not require destruction between lessons or record the current stack as destroyed.

## Context to preserve

- The photo flow is S3 → SQS → Lambda, with a separate SQS DLQ and partial batch responses. `ProcessImageQueue` decodes each notification, skips S3 test messages, calls the existing `ProcessImage` method and returns failed SQS message IDs while continuing the batch. There is no SNS topic in module 1.
- The step 3 Go build and full unit tier passed locally. Step 4's Terraform formatting and whitespace checks passed; deployment and good-photo e2e evidence came from me. Integration results were not separately inspected by the assistant. Detailed results are in the lesson 8 plan section.
- Lesson 7, module 2 is complete, including the deliberate 503, recovery HTTP 200/e2e pass, README resilience table and [resilience notes](./notes/07-2-resilience.md). Keep the normal two-second SDK HTTP timeout, three total attempts, maximum one-second backoff, shared earlier handler deadline and no-circuit-breaker decision. Do not repeat the old failure trial.
- Keep Parameter Store under `/hands-on/06/<stage>` and settings defaults as a plain `Settings` value. Startup and writers do not fetch settings; reads refresh them at most once every five minutes. Do not restore the removed settings API from `6fa708c`. See the [settings README](../golang/internal/settings/README.md) and [configuration notes](./notes/07-1-configuration.md).
- Check [logs-insights.md](./logs-insights.md) whenever a query or log-field change comes up. The queue handler's `message_id` field is documented there. No new Logs Insights query was run for the queue implementation or confirmation.

## Other outstanding work

- Lesson 7, module 1 step 6: reconcile the README wrap-up with my earlier session before checking the whole step. Its runtime checks and prior destroy are confirmed. That destroy was followed by a new deployment; it does not establish cleanup of the current stack.
- The earlier destroy delay is resolved. Lambda ENIs delayed network deletion; preserving role permissions longer is only a possible future change, not an implemented fix or a confirmed cause. No manual ENI detach/delete was suggested or run.
- Package reviews are paused: `internal/storage`, `internal/models` and `internal/db` are reviewed and have package READMEs. The workflow review is complete. Older-tutorial revision is also paused: 01, 02a and 02b are done.
- Courses 7–12 are read and planned; next on Skill Builder is course 13. Continue building in lesson order. Lesson 8's remaining steps and lessons 9–12 are not implemented. Agreement status, future choices and the later frontend idea live in [plan.md](./plan.md); read the relevant section when that lesson starts.

## Documentation workflow

I agreed on 2026-11-13 to keep lasting rules in `AGENTS.md` and brief step results in `plan.md`. **Prepare a handover only when I say “agent prepare handover” or explicitly request one**: read and follow [AGENTS_PREPARE_HANDOVER.md](../../AGENTS_PREPARE_HANDOVER.md) at that time. Do not read or run the checklist on ordinary prompts or automatically at session end. The checklist and trigger rule are written, and this handover was prepared at my explicit request. The starter prompt is ready for the next session. This session changes documentation only; no Go tests, Terraform commands, builds or AWS checks were run.

Useful entry points: [tutorial README](../README.md), [lesson summaries](./refreshers/index.md), [workflow](../../.github/workflows/06-online_store_product_catalog_api.yaml) and [new-session prompt](../../handover-prompt.txt).
