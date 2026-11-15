# Lesson 8, module 1 — Queues and topics

I put an SQS queue between S3 and the photo Lambda so failed upload notifications have somewhere to wait, retry and eventually be inspected. The photo stays in S3; the queue holds its notification. The course's Python examples use orders, payments and customer notifications. I apply the same ideas to photo metadata in Go. The [course samples](../../../aws-skill-builder/training/aws_developer/08-adding_asynchronous_processing/sample_code/01-queues_and_topics/) stay separate from my implementation.

## When I use asynchronous processing

With synchronous work, the caller waits for a result. My product API stays synchronous because a client needs to know whether a product exists or an update succeeded.

With asynchronous work, the caller can finish before the background work finishes. An S3 upload can succeed before `image_key` appears on the product. My photo e2e test polls for that metadata instead of expecting it immediately.

A queue separates the producer from the worker and buffers work when the worker cannot keep up. It also adds things I must handle: delayed results, retries, duplicate messages and monitoring. I start synchronous when the caller needs the answer; I use background processing when it has a clear purpose.

## SQS and SNS have different jobs

| Service | What it does | How it applies to 06 |
|---|---|---|
| SQS queue | Workers receive messages and process work. Multiple workers share the work; a message can still be delivered again. | My photo Lambda consumes upload notifications. |
| SNS topic | A publisher sends a message to a topic, and SNS delivers it to matching subscriptions. This is fanout. | Product-change email is planned for module 2. I have no SNS topic in module 1. |

If several independent services each need their own copy, they need separate subscriptions, such as separate SQS queues subscribed to an SNS topic. Adding another worker to my existing photo queue shares its work; it does not give each worker a copy of every notification.

## My photo flow

```text
Client uploads products/{id}/main.jpg to S3
  → S3 sends an upload notification to SQS
  → Lambda polls the queue and calls ProcessImageQueue
  → ProcessImage saves the photo metadata on the product
  → successful messages are deleted; failed messages can retry
  → repeatedly failing messages move to the DLQ
```

My [queue definitions](../../terraform/sqs.tf) and [Lambda mapping](../../terraform/lambda.tf) set these values:

| Setting | My value | Why |
|---|---|---|
| Queue type | Standard | This build does not require strict ordering. |
| Main queue visibility timeout | 60 seconds | Leaves time for the ten-second Lambda and retry handling. |
| `maxReceiveCount` | 5 | Gives processing several attempts before moving the message aside. |
| DLQ retention | 14 days | Keeps failed notifications available for investigation. |
| Batch size | Up to 10 messages | Lets one invocation process several notifications. |
| Batch window | 0 seconds | Adds no deliberate wait to collect a larger batch; ten is a maximum, not a requirement. |
| Partial batch responses | `ReportBatchItemFailures` | Lets the handler report which messages failed. |

AWS recommends a visibility timeout of at least six times the Lambda timeout, plus any batch window, and a receive limit of at least five. My 60 seconds is six times ten seconds, with a zero-second batch window. These are the settings for this build, not values I would copy into every application. See [AWS's configuration guidance](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-configure.html).

## Visibility timeout and retention

I keep these two clocks separate:

- **Visibility timeout:** how long a received message is hidden from other receives. Receiving it does not delete it. If processing does not succeed, it can become available again after the timeout.
- **Retention:** how long SQS keeps the message before it expires. A failed message does not stay forever.

The visibility timeout starts when the message is received, not when the handler finishes. My failure happened quickly, but the next attempt still arrived roughly a minute after the previous receive.

The DLQ is another queue. My source queue's **redrive policy** points to it and sets the receive limit. A message that keeps failing is a **poison message**. Moving it aside preserves evidence without leaving it in the main queue indefinitely.

The DLQ does not fix or automatically replay a message. After finding and correcting the cause, I could deliberately redrive it. Redrive was not part of this check.

For a standard queue, expiry still uses the original enqueue time after a move to the DLQ. The configured 14 days is not a fresh 14 days starting at that move. See [AWS's DLQ documentation](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html).

## Lambda does the polling

S3 sends a message to the queue. The **event source mapping** tells Lambda which queue to poll and which function to invoke. My Go handler does not call `ReceiveMessage` in a loop or delete messages itself.

Lambda invokes the handler synchronously for each batch, even though the overall upload-to-metadata flow is asynchronous from the client's point of view. The queue handles redelivery; the old direct S3 trigger's two additional asynchronous Lambda retries are no longer the rule for this flow.

The course shows long polling and a script that suggests worker capacity from queue depth. I leave polling and consumer scaling to the Lambda mapping. I did not add a separate scaling script or custom polling settings. See [Lambda's SQS polling behavior](https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html).

## The Go handler opens two envelopes

My [ProcessImageQueue handler](../../golang/internal/api/image_queue_handler.go) receives an `events.SQSEvent`. Its `Records` are SQS messages. Each message's `Body` is JSON containing an S3 notification, which has its own S3 `Records`.

I decode the body and pass those S3 records to the existing `ProcessImage` method. That method decodes the object key and calls `SetImage` with the key, size and upload time. It uses the notification's metadata rather than downloading the photo. I reuse the earlier Lambda deadline; another message does not get a fresh ten-second budget.

The handler treats different inputs deliberately:

- `s3:TestEvent` is a successful skip. It tests the notification destination and contains no photo to save.
- Malformed JSON or an unexpected notification with no records is a failed SQS message.
- An unrelated photo key is skipped with a warning by `ProcessImage`.
- A recognised photo key whose database save fails is a failed SQS message. A missing product is a save error too.

## Partial batch responses

Without partial batch handling, a failed invocation can cause the whole batch to return, including messages already processed successfully. I want to keep processing later messages when one fails.

My handler collects failed SQS message IDs and returns an `events.SQSEventResponse` with a nil function error. For one failed message, the response has this shape:

```json
{
  "batchItemFailures": [
    {"itemIdentifier": "failed-sqs-message-id"}
  ]
}
```

The mapping must enable `ReportBatchItemFailures` too. Returning the failure list without that setting does not activate partial batch handling. Returning a function error fails the whole batch instead. The failure unit here is the SQS message: if it contains several S3 records and one fails, retrying that message can repeat earlier records inside it. See [AWS's partial batch response guidance](https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html).

This also explains why a normal Lambda `END` and `REPORT` do not prove every message succeeded. The invocation can return normally while its response asks for individual messages to retry.

## Three permissions and connections

I needed each part of the path:

1. The **queue policy** allows the S3 service to send messages. It restricts that access to my product-images bucket ARN and account ID. Terraform creates the policy before configuring the bucket notification.
2. The **process-image execution role** has `sqs:ReceiveMessage`, `sqs:DeleteMessage` and `sqs:GetQueueAttributes`, restricted to the main queue ARN. Other Lambda roles do not get this policy.
3. The **event source mapping** connects the queue to the function. It waits for the role attachment and references the Lambda resource so the handler update is part of the deployment order.

I removed the old permission for S3 to invoke the function directly. A queue policy allows S3 to send work; it does not create a consumer. Deploying routing before the handler and mapping were ready left photo metadata unsaved and made the photo e2e test fail.

## Duplicate messages and different retry layers

A standard queue can deliver messages more than once and does not guarantee their order. Partial batch responses reduce unnecessary repeats; they do not guarantee exactly-once processing.

My [SetImage method](../../golang/internal/repository/product_repo.go) writes the photo key, size and original event time without increasing the product version. Repeating the same event writes the same metadata. Its existence condition prevents a missing product from being created with only photo fields.

That protects the repeated-event case. I have not added sequencing to prevent an older upload event from arriving after a newer one and overwriting its metadata. Strict ordering or latest-upload protection would need a separate design; I did not add a FIFO queue here.

SDK retries and queue retries are separate. The SDK may retry one DynamoDB call inside an invocation. A queue retry invokes the handler again for the notification. The five receives are total processing attempts, including the first attempt, rather than five retries after it.

## Monitoring and following one message

The course reads visible and in-flight counts and queue-depth metrics before suggesting more or fewer workers. In 06, I use those counts to understand the queue while Lambda manages its consumers. A growing backlog means work is arriving faster than it is finishing; a DLQ message means a notification needs investigation.

The logs have two useful identifiers:

- `message_id` follows the SQS message across retries.
- `request_id` identifies one Lambda invocation and changes on the next attempt.

`process_image failed` records the failed photo save. `image queue message failed` records which queue message needs retrying. Those two lines can describe one failed attempt, so I count distinct invocations rather than every error line. I keep log-field definitions in [logs-insights.md](../logs-insights.md); I checked log streams directly for this trial and ran no new Logs Insights query.

## What the course teaches about SNS

The course creates customer-notification, system-alert and inventory-alert topics. It subscribes endpoints such as email, SMS, HTTP/S and SQS, and publishes confirmations or stock alerts. A separate notification-dispatcher Lambda can receive the SNS message and choose the work to do.

The message body is the content. **Message attributes** are extra named values, such as `customer_tier` or `order_type`, that can help route it. They do not create priority scheduling by themselves. The course also puts priority and customer-tier attributes on SQS messages; my S3 notifications need no custom attributes.

SNS **subscription filters** decide which messages a subscriber receives. The course filters premium/VIP customers and express/same-day orders. Filters can use message attributes or a JSON body, depending on their scope. In 06, an email subscription is planned for module 2; I have not built these customer filters. See [SNS filtering](https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html).

The publisher can supply different text for delivery protocols, such as a detailed email and a short SMS, using a JSON message structure with a default message. SNS also has delivery retries. The sample's custom HTTP retry policies apply to HTTP/S delivery; I must not assume they change email or SQS retry rules. See [SNS delivery policies](https://docs.aws.amazon.com/sns/latest/dg/sns-message-delivery-retries.html).

The samples pass topic ARNs through Lambda environment variables. When I build module 2, Terraform will manage those references, publishing permissions, subscriptions and any Lambda invoke permission needed. Permission to invoke a Lambda and a subscription connecting it to the topic are separate things.

I keep SNS out of this module. Saving a product and then publishing from the API handler could save the data but lose the notification if publishing fails. Module 2's design uses DynamoDB change records instead; the [plan](../plan.md) tracks its implementation and deployment checks.

## Workflow failures and rollback

The course's order workflow validates inventory, processes payment, creates shipping and updates analytics. It tracks completed steps and tries to undo them in reverse order when a later step fails, such as refunding a payment after shipping fails. It continues trying other undo actions even if one undo fails, and reports failures through notifications.

I understand this as **compensation**: another action tries to undo an earlier action. A queue does not make several external services one database transaction, and retrying the message can repeat completed work.

06 has no orders, customers, payment or shipping service. I did not copy the workflow or rollback handlers into Go. My background task saves photo metadata, so the relevant protections are safe repeated writes, error reporting, retries and a DLQ.

## What I checked in AWS

The good-photo e2e test passed after the consumer was deployed. For the deliberate failure, the complete object key mattered:

| Upload | What I observed |
|---|---|
| `products/not-a-product/red_fox.jpeg` | Did not match the configured `.jpg` notification filter. |
| `products/not-a-product/red_fox.jpg` | Reached Lambda, then was skipped with a warning because the handler expects `main.jpg`. |
| `products/not-a-product/main.jpg` | Reached the database save and failed with `product not found`. |

On 2026-11-13, I supplied logs showing five failed invocations from 09:24:57 to 09:28:57 UTC, roughly a minute apart. All had message ID `04c5dd53-8c9b-4803-92ee-0d3e916ee276` and different request IDs.

My SQS screenshots then showed the same message in the DLQ, with zero available messages and zero in flight in the main queue. The DLQ console showed receive count six, consistent with five worker receives plus my console receive. The count includes receives across queues, not only Lambda invocations. See the [ReceiveMessage attributes](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_ReceiveMessage.html).

These are my supplied logs, screenshots and e2e confirmation; the assistant did not inspect the live account independently. The earlier queue-handler unit tests cover success, mixed outcomes, S3 test messages, invalid notifications, repository failures and the shared deadline. I did not rerun tests or deploy for these notes.

## What remains outside this module

SNS notifications and product-change events belong to module 2. I left out FIFO queues, custom message attributes, a queue-depth scaling script, order workflows and customer notifications for the reasons above. The [plan](../plan.md) records the scope and later testing ideas.

Cleanup remains explicitly deferred so I can reuse the stack. The cache and SSM interface endpoint continue to incur charges. Completing these notes does not mean the stack was destroyed.
