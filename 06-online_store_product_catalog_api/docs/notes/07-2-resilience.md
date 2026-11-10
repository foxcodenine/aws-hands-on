# Lesson 7, module 2 — Resilience

I want a slow or failing dependency to have a clear outcome: retry it briefly, use a fallback if one is valid, or return an error before Lambda runs out of time. I built this in Go; the course's Python samples stay in [the course folder](../../../aws-skill-builder/training/aws_developer/07-advanced_lambda_patterns_for_optimization_and_resilience/sample_code/02-circuit_breakers_and_retries/).

My service-by-service choices are in the [README decision table](../../README.md#resilience-decisions). This note explains why I chose them.

## The four protections from the lesson

I distinguish four ideas:

- A **timeout** limits how long I wait for work to finish.
- A **retry** gives a temporary failure another chance, with a wait between attempts.
- A **circuit breaker** stops sending calls for a while after repeated failures.
- A **bulkhead** keeps one part of an application from taking all the capacity that other parts need.

In 06, I use time limits and SDK retries. I already have fallback for the optional cache and remembered settings. I leave circuit breakers and reserved concurrency out of this build.

## One place for AWS connection settings

I use [awsconfig.Load](../../golang/internal/awsconfig/awsconfig.go) to prepare the SDK configuration for DynamoDB, S3 and Parameter Store. Each service still has its own client constructor.

This is separate from my `settings` package. `awsconfig` controls how AWS requests are made. `settings` holds the cache switch and product TTL, reads Parameter Store and remembers those application values.

Moving the existing SDK loader into `awsconfig` did not change behavior in step 1a. Steps 1b and 2 then gave that shared function its retry and timeout rules.

## Retries, backoff and jitter

I set the standard SDK retryer to **at most three attempts total**: the first call and up to two retries. A non-retryable error, an expired context or an exhausted retry quota can stop it earlier. Three is a limit, not a promise to repeat every failed request.

I cap the wait between attempts at one second. Backoff means increasing the wait after repeated failures. Jitter varies waits so many callers do not all retry together. I leave the delay strategy to the SDK rather than write my own loop or choose a jitter formula.

The course compares three jitter styles:

- **Full jitter:** choose a random wait between zero and the current backoff limit.
- **Decorrelated jitter:** use the previous wait to choose the next random wait.
- **Equal jitter:** keep half the backoff fixed and randomize the other half. The course recommends this as a general default.

For 06 I keep the SDK standard retryer. I do not copy the course's equal-jitter function into the application or guarantee that my capped SDK delays follow that formula.

The SDK also has a retry quota: retries use tokens, so a struggling service does not receive unlimited repeat requests. My configuration supplies a new retryer for each client, giving each its own quota. I left adaptive mode out because it can also delay the first attempt. The [Go SDK retry documentation](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-retries-timeouts.html) describes these controls.

The Python sample's `max_retries=3` allows the initial call plus three retries. Go's `MaxAttempts=3` includes the initial call. I avoid a separate application retry loop: three application attempts around three SDK attempts could make nine calls for one operation.

## Two different time limits

I set the SDK HTTP client timeout to **two seconds per attempt**. It covers the HTTP exchange, rather than the whole SDK operation with retries and waits.

For one operation, I plan for three two-second attempts and two waits of at most one second: about eight seconds. That is a planning budget, not an exact bound for all handler work; validation, other dependency calls and response preparation also take time.

Lambda supplies a deadline in the handler's context. In [requestContext](../../golang/internal/api/request_context.go), I subtract one second and use the resulting child context for request work. Lambda's ten-second timeout stays unchanged. Calls that honor the context stop earlier, leaving time to return a response.

Each product or photo handler prepares that context once and calls `defer cancel()` to release its timer when the handler returns. Repository and signing calls receive the same context. `ProcessImage` shares it across the whole event. Local calls without a deadline keep their original context.

The earliest limit wins. Parameter Store still has a **one-second limit for the whole settings load**, including its SDK attempts and waits. It can stop before the shared two-second HTTP timeout or before all retries finish. Cache commands still have their own 500 ms limit.

## Returning a useful error

I renamed `isThrottled` to [isTemporary](../../golang/internal/repository/product_repo.go) because it now recognizes more than request throttling. It also checks expired context deadlines, HTTP/network timeouts and AWS timeout codes, including inside wrapped errors.

All six DynamoDB repository methods map these failures to `ErrUnavailable`. The existing API response helper turns that into HTTP **503**, with `service_unavailable`, a try-again-later message and the Lambda request ID. Other unexpected errors remain 500. Validation, missing products and version conflicts keep their existing responses.

This classification does not run another retry loop. The SDK has already handled retries, or the context has stopped the operation. A 503 tells the caller that trying again later may work.

## Keeping optional parts optional

I need DynamoDB to read or save a product. If it fails after the allowed work, I return an error rather than invent product data.

The cache only keeps copies. A failed cache read or unreadable cached JSON falls back to DynamoDB. A failed cache save does not discard a successful product read. A failed invalidation after a successful write logs a warning; an old copy can remain until its TTL expires.

For Parameter Store, I keep the last good settings, or defaults before the first successful load. A failed refresh logs a warning and records the attempt time. Later requests reuse those values for five minutes before trying again, rather than making every request wait for another failing load.

These are my examples of graceful degradation: the API continues with less speed or older configuration when an optional dependency fails. The course also shows critical payments failing the operation, shipping using an estimate, and inventory/email work being queued. 06 has no checkout, so I apply the idea to the cache and settings instead of adding payment or shipping code.

## S3 links and the photo trigger

I create upload and download links locally in the [presigner](../../golang/internal/storage/presigner.go). Creating a link does not upload a photo, download one or check S3 for its existence. The API checks the product in DynamoDB first, and the client later transfers the photo directly to S3. The link's one-hour lifetime limits its use; it is separate from an HTTP attempt timeout. A signing failure keeps its existing 500 response.

S3 invokes `process_image` asynchronously. The handler saves photo details in DynamoDB and returns an error if that save fails. The SDK may retry the database call inside one invocation; Lambda's asynchronous retry repeats the whole event after a function error. Those are different layers of retry.

By default, a function error gets two additional Lambda attempts, with waits of about one minute and then two minutes. This is separate from Lambda's handling of throttling or service errors. Events can repeat, and retrying a batch can repeat earlier successful records. `SetImage` rewrites photo fields without increasing the product version. [AWS documents the asynchronous retry behavior](https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html).

I have not configured a dead-letter queue or failure destination for the direct trigger. Once Lambda gives up on an event, I have no durable failure queue to inspect. This is a deliberate remaining gap: the "After the course" item points to lesson 8's proposed S3 → SQS → Lambda flow with an SQS DLQ.

## Why I did not add a circuit breaker

The course's payment example has three states. **Closed** allows calls, **open** refuses them for a while, and **half-open** allows recovery checks. Its example opens after five failures, waits thirty seconds before trying again and requires two successful recovery calls to close.

The course also wraps a breaker, retries and an optional fallback in a service helper, with different settings for payment and shipping. I would consider that kind of protection for an important external service I do not control.

For 06, I keep the simpler decision already made in lesson 5: SDK retries and deadlines for DynamoDB, short limits and fallback for the cache, and remembered values for settings. A breaker would add state and recovery rules. I can revisit it if a third-party API arrives or evidence shows repeated cache failures consuming too much request time.

## Isolation and other choices left out

I use a separate Lambda for each kind of handler. These functions still share account concurrency limits. I have not reserved concurrency as a bulkhead; that needs spare account capacity and evidence about which handler needs protection.

I also leave `Retry-After` handling to a future third-party HTTP integration. I let the AWS SDK decide when an AWS error is retryable and do not add a custom retry manager.

## What I checked

My unit tests cover the SDK settings, request deadlines, context propagation and temporary-error mapping. They include errors that should stay ordinary failures, so an unrelated problem does not silently become 503.

For the live check, I temporarily changed the HTTP timeout to one millisecond and deployed it. A fresh product ID forced a DynamoDB lookup rather than a cache hit. On 2026-11-08, I received the expected structured 503 with a request ID. The normal e2e tests failed during that deliberate trial too.

I restored two seconds in both the source and configuration test, committed it in `1ad90d8`, and deployed again. On 2026-11-10, `GET /products/prod_001` returned HTTP 200 with the expected product, and I confirmed the recovery e2e tests passed. Step 5 is complete; I do not need to repeat the failure trial.

On 2026-11-10 I chose to defer cleanup and reuse the deployed infrastructure for the next lesson. Destroying between lessons is not required; the cache and SSM interface endpoint continue to incur charges while I keep them. The [handover](../handover.md) records the current API and stack status.
