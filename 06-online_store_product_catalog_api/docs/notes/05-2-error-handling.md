# Error handling and resilience

What I learnt from the Skill Builder course *Testing and Error Handling*, module 2 ("Error Handling and Resilience"), and how it applies to 06. The course is in Python; its code is in [`aws-skill-builder/…/05-testing_and_error_handling`](../../../aws-skill-builder/training/aws_developer/05-testing_and_error_handling/sample_code/02-error_handling_and_resilience/). Testing, module 1, is in [`05-1-testing.md`](./05-1-testing.md).

## Why it matters

When something fails in production, two people need to know about it:

- **the customer**, who should get a clear message: was it their fault (fix the request) or ours (try again later)? A vague "Internal Server Error" when a product is out of stock helps nobody.
- **me**, who needs to see what failed and why, so I can fix it. A failure that leaves no trace can't be fixed.

## Two ways a Lambda gets called

How a function is called decides who sees the error, and who retries.

| | Synchronous | Asynchronous |
|---|---|---|
| **Examples** | API Gateway | S3 events, SNS, EventBridge |
| **Who waits for the answer** | the caller, straight away | nobody: Lambda accepts the event and runs it in the background |
| **When it fails** | the error goes back to the caller | Lambda **retries on its own, twice by default** |
| **After the last retry** | — | the event is **gone**, unless a DLQ or a Destination catches it |
| **My job** | catch errors in the function and answer with the right HTTP status and message; log them | make sure no failed event disappears (DLQ or Destination), and alarm on it |

**06 today:** every Lambda is called synchronously by API Gateway. So the first column is what applies now. The second arrives with phase 2 (SQS, SNS, EventBridge).

## Structured error handling

**What early Lambda code looks like:** one `try/except` around the whole handler that catches everything and returns 500. It works, but it loses information. The customer can't tell whose fault it was, and I can't tell from the logs which kind of failure happened.

**The pattern:**

1. **Name the kinds of failure** your code can hit, one error type each, in the words of the domain: product not found, validation failed, database unavailable.
2. **Raise them where they happen.** The rest of the code stays focused on the happy path; the errors describe what went wrong.
3. **Translate them into HTTP answers in one place,** the handler: not found → 404, validation → 400, database down → 503.
4. **Keep a catch-all at the end** as the safety net. Log the real error for me; give the customer a generic message, never a stack trace or internal details.

**Go (06):** this is already how 06 works.

- The "error types" are **sentinel errors** in the repository: `ErrProductNotFound`, `ErrProductExists`, `ErrVersionConflict`.
- The handler translates them with `errors.Is`: 404, 409, and so on.
- The catch-all is `fail()`: the real error goes to the log, the caller gets `"Internal server error"`.
- The 4xx answers go through `reject()`, logged at WARN, because nothing is broken on our side.

## A good error response

It has **three parts**, from the video:

| Part | Tells… | Example |
|---|---|---|
| **Status code** | the client *how* to handle it, following HTTP's meaning | 400, 404, 409, 503 |
| **Error code** | a program *which* failure it was, so it can act on it | `validation_error`, `product_not_found` |
| **Message** | a human what went wrong | "Product prod_999 not found" |

The course's structured version adds:

- **`timestamp`** and **`request_id`**, so a customer's complaint can be matched to my logs
- **`details`**, e.g. the list of fields that failed, or "requested 5, available 2"
- **`suggestions`**, what to do next: "Ensure price is a positive number", "Reduce quantity to 2 or less"

**Don't make customers parse a string to find out which field is broken. Give them structure.**

```json
{
  "error": {
    "type": "validation_error",
    "message": "Product data validation failed",
    "timestamp": "2026-09-28T10:15:00Z",
    "request_id": "c6af9ac6-…",
    "details": ["title: …", "price: …"],
    "suggestions": ["Ensure price is a positive number"]
  }
}
```

### Which status code

| Code | When | Whose fault |
|---|---|---|
| 400 | bad input: missing id, invalid JSON, validation failed | the caller |
| 404 | the product doesn't exist | the caller |
| 409 | conflict: already exists, or someone else changed it | the caller (refresh and retry) |
| 500 | something unexpected broke | ours |
| 503 | a dependency is down or overloaded: "try again later" | ours, and temporary |

### Context-aware messages

The same error can say more when you know what the customer was doing. A missing product found through a search can suggest searching again for that term; one found in a category can suggest browsing the category. A failed checkout says what to check: the card, the address.

**Go (06):** before lesson 5, answers were `{"error": "Product not found"}`: a message only, and validation problems joined into one string, the "parse a string" problem. Now every error answers `{"error": {"code", "message", "request_id"}}`, and validation problems come back as a `details` list. It's all built in `internal/api/response.go`.

## Graceful degradation

If a function depends on three services and the least important one is down, the function shouldn't fail.

The video's example: the product page adds "you might also like" recommendations from a separate service. If that service is down, return the product **without** recommendations. The customer still gets the product; they just don't see recommendations this once.

**06:** every call today is essential: without DynamoDB there's no product. Degradation becomes relevant when something optional arrives (a cache in phase 2, for example: if the cache is down, read from the table).

## Logging

When a function fails, the logs are how I find out why.

- **Log enough to debug:** the request id, the operation, the relevant parameters, and the error's type and message.
- **Never log sensitive data:** customer names, account numbers, anything personal (PII). Only with a documented reason and matching access controls.
- **Log JSON, not free text.** A JSON line can be searched field by field in CloudWatch Logs Insights; a string can't.

**Go (06):** logs are JSON (`slog`, set up in `internal/logging`). Since lesson 5, every WARN and ERROR line carries the **request id** (Lambda puts it in the handler's `ctx`, and `lambdacontext.FromContext(ctx)` reads it), and ERROR lines also name the operation and product: `op`, `id`, `err`, `request_id`. No request bodies and no caller ARN are logged.

## Dead-letter queues (DLQs)

**Asynchronous only.** For a synchronous call the caller already sees the error.

- **The problem:** an async event that fails all its retries disappears. That can mean lost customer data and missed events, and nobody notices.
- **The fix:** give the Lambda a DLQ: an **SQS queue** (most common) or an **SNS topic**. After the last retry, Lambda puts the failed event there by itself.
- **What it gives me:**
  - the event isn't lost
  - I can watch the queue depth and **alarm** when failures spike
  - I can open failed events and see what went wrong
  - once the bug is fixed, I can **replay** them
- **The course's queue settings:** keep messages 14 days (the maximum), a 5-minute visibility timeout, 20-second long polling.
- **Processing a DLQ:** read the messages; decide for each whether it's worth retrying:
  - timeout, rate limit → **retryable**, after a delay
  - validation error, not found → **not retryable**: retrying gives the same answer
  - unknown → retry, with a longer delay
  - Delete a message only after it succeeded. If processing it fails, leave it in the queue for someone to look at.
- **Its limits:**
  - it holds the failed event, plus little else: the request id and error code are in the message attributes; no response, no internal state
  - only failures go there, never successes

## Lambda Destinations

**The newer alternative to DLQs, also async only.** They fix the DLQ's limits:

- a destination **on success** and one **on failure**
- **four kinds of target:** SQS queue, SNS topic, another Lambda, an EventBridge bus
- **a richer message:** the original event (`requestPayload`), plus the response (`responsePayload`) or the error (`errorMessage`), and context such as the function name
- on the same setting: **how many retries** (0–2) and **how old an event may get** before it's dropped (`MaximumEventAge`)

Uses:

- **success** → a Lambda that does the next step, or updates metrics, or tells the inventory team a product was added
- **failure** → a queue for triage and alerts
- **chaining steps:** validate → update inventory → update the search index, each with its own success and failure route. A failed inventory update goes to a rollback function. Validation gets **0 retries** (retrying won't fix bad data); the search index gets 3 (it's safe to retry).

**Rules of thumb:**

- **New code: Destinations.** More flexible, more context. **Existing DLQs: keep them**; no urgent reason to move.
- **Not sure where to start?** Send failures to an **SNS topic**, and subscribe an **SQS queue** to it. Adding another alert later means adding a subscriber, not changing the Lambda.
- **Configuring the destination is step 1. Step 2 is an alarm:** a CloudWatch alarm on the failure queue's depth. **"A DLQ without an alarm is just a place where your data goes to die."**

**06:** nothing is async yet, so there's nowhere for a DLQ or a Destination to catch anything. They arrive with phase 2's SQS, SNS and EventBridge. In Terraform, a DLQ is `dead_letter_config` on `aws_lambda_function`, and Destinations are `aws_lambda_function_event_invoke_config`.

## Retries, and when they make things worse

### The retry storm (from the video)

A Lambda called a payment API a few hundred times a second, retrying up to 3 times on failure. The payment API had a partial outage: about 30% of requests timed out.

- Each call now made up to **4 requests** (the original + 3 retries).
- Traffic went from a few hundred a second to **over 1,000 a second**, to a service that was already struggling.
- More requests → more timeouts → more retries → more requests. **The retries were keeping the outage going.**

This is a **retry storm** (or thundering herd). "If it failed, try again" is the instinct, but at scale, trying again can be what stops the recovery. Retrying straight away makes it worse: every failure retries within milliseconds of the others.

### The fixes, used together

1. **Exponential backoff:** each retry waits longer than the last: 1 s, 2 s, 4 s… (with a maximum). The service gets time to catch up between waves.
2. **Jitter:** a bit of randomness in each wait. If 1,000 functions fail at the same moment, without jitter they all retry at exactly 1 s, then exactly 2 s: bursts of 1,000. With jitter they retry at 0.7 s, 1.2 s, 1.5 s…, spread out. The course adds up to 10%.
3. **Only retry what can succeed:**
   - retry a timeout, a rate limit, a service that's down for a moment
   - don't retry "not found", "insufficient stock", bad input: the answer won't change
4. **A policy per operation:**

   | Operation | Retries | Why |
   |---|---|---|
   | product lookup | 2, short waits | the customer is waiting |
   | inventory update | 3 | important, and safe to repeat |
   | payment | 1 | money: never risk charging twice |
   | search index update | 5, long waits | can wait, safe to repeat |

5. **A circuit breaker:** a small state machine between my code and a flaky service.

   | State | Meaning | What happens |
   |---|---|---|
   | **Closed** | normal | calls go through; failures are counted |
   | **Open** | too many failures in a row | calls **fail fast** without trying the service at all, for a while |
   | **Half open** | the wait is over | a test call goes through: success → closed, failure → open again |

   The open state is what **stops** the storm: no traffic from me while the service recovers. While it's open, degrade gracefully: cached data for a lookup, "queued for later" for a payment. Alert when a breaker opens, and send its state to CloudWatch as a metric.

**The team's fix:** jittered backoff, plus a circuit breaker that opened after 5 failures in a row, for 1 minute. At the next outage the circuit opened, the payment API recovered **in minutes instead of an hour**, and customers got a fast "service unavailable" instead of a multi-second timeout.

**Faster failure beat slower retries. Retries are a tool, not a default.**

### The AWS SDK already retries

The AWS SDKs retry temporary failures by themselves, with exponential backoff and jitter. **For calls to AWS services, don't write your own retry loop.** Retries and circuit breakers are for my *own* downstream calls: third-party APIs, my own services, anything the SDK doesn't manage.

**Go (06):** `aws-sdk-go-v2` uses its *standard* retryer by default: up to 3 attempts, exponential backoff with jitter. 06 only calls DynamoDB, so there's no retry code to write and no breaker to add. Two things I do need to know:

- **A retry can make the Lambda time out.** Lambda's default is **3 seconds**. If DynamoDB is slow and the SDK is still retrying, the Lambda is killed, and API Gateway answers with its own 502, not mine: no error code, no request id, no CORS headers. So every 06 Lambda now sets `timeout = 10` in Terraform, under API Gateway's 29 seconds. (Not from the course: this is where its retry advice meets Lambda.)
- **Throttling after the last retry is temporary, so it should be a 503, not a 500.** 06 now does this: the repository's `isThrottled` spots the three throttling codes and returns `ErrUnavailable`, and `fail()` answers 503 `service_unavailable`.

## AI for finding the cause

Give an assistant (the course uses Kiro) the error, or point it at the failing code: it explains the error, ranks likely causes, and proposes fixes. With MCP servers connected, it can also query CloudWatch Logs for patterns, match failures across invocations, and summarise what changed before the errors started.

1. Start with the structured error: type, message, request id.
2. Ask it to explain unfamiliar errors and rank likely causes, for *my* code.
3. For repeated failures in a DLQ, have it group the messages by root cause.
4. Fixes go through my normal review and tests. **The assistant proposes; I decide.**

**Its limit:** it's only as good as the evidence. Good logs, request ids and structured errors make its answers sharper. Check any root cause it suggests against the logs before shipping a fix. That's one more reason for the request id and the error codes.

## Things to watch in the course's code

The course says its code shows patterns, not scripts to run. A few things that wouldn't work as written:

- `create_error_response` reads `context.aws_request_id` but has no `context` parameter; the `'context' in globals()` check makes it `None`. The request id has to be passed in.
- The circuit breaker holds its lock *during* the call, so every call waits for the one before it.
- `log_circuit_breaker_metrics` builds a `metrics` dict and never uses it.
- The DLQ is shown on the product API, but API Gateway calls Lambda synchronously, so that DLQ would never receive anything. DLQs and Destinations need an async source.

## Where 06 is

| Area | Now | Next |
|---|---|---|
| Error types | sentinel errors, translated with `errors.Is`; `ErrUnavailable` for a busy DynamoDB; `fail()` as the catch-all | — |
| Error response | `{"error": {"code", "message", "request_id"}}`, validation problems as a `details` list | — |
| Status codes | 400, 404, 409, 500, and 503 when DynamoDB is still throttling after the SDK's retries | — |
| Logging | JSON (`slog`), WARN for 4xx and 503, ERROR for 500; `request_id` on every line, `op` and `id` on errors, nothing personal | — |
| Timeouts | 10 s on every Lambda, set in Terraform | — |
| SDK retries | the SDK's defaults (backoff and jitter); `isThrottled` only labels what's left after them | — |
| DLQ / Destinations / alarms | — (nothing async) | phase 2 |
| Circuit breaker, degradation | — (only DynamoDB, which is essential) | when a non-AWS or optional dependency arrives |

Built in lesson 5, module 2, in [`plan.md`](../plan.md).
